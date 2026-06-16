package restful

import (
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"fun.happy-dolphin/StackRythm/server/store"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var (
	EMPTY_FILTER            = map[string]any{}
	DEFAULT_PAGE_SIZE int64 = 20
)

type RestfulServer struct {
	addr     string
	basePath string
	engine   *gin.Engine
	apiGrp   *gin.RouterGroup
}

type TargetPayload struct {
	TargetID       string   `json:"targetId"`
	TargetName     string   `json:"targetName"`
	TargetCategory string   `json:"targetCategory"`
	TargetGroupIDs []string `json:"target_group_ids"`
}

func (srv *RestfulServer) Run() error {
	return srv.engine.Run(srv.addr)
}

func (srv *RestfulServer) Register() {
	apiGrp := srv.engine.Group(srv.basePath)

	apiGrp.GET("/targetGrp", QueryTargetGroupByPage)
	apiGrp.POST("/targetGrp", SaveTargetGrp)
	apiGrp.DELETE("/targetGrp", DeleteTargetGrp)
	apiGrp.GET("/target", QueryTargetByPage)
	apiGrp.POST("/target", SaveTarget)
	apiGrp.PUT("/target", UpdateTarget)
	apiGrp.DELETE("/target", DeleteTarget)

	srv.apiGrp = apiGrp
}

func NewRestfulServer() *RestfulServer {
	engine := gin.Default()

	srv := &RestfulServer{
		addr:     "0.0.0.0:24161",
		basePath: "/api_v1",
		engine:   engine,
	}
	srv.Register()

	return srv
}

func QueryTargetGroupByPage(c *gin.Context) {
	pageNo := int64(1)
	pageNoStr := c.Query("pn")
	if pageNoStr != "" {
		parsedPageNo, err := strconv.ParseInt(pageNoStr, 10, 64)
		if err != nil || parsedPageNo <= 0 {
			c.JSON(400, gin.H{"error": "invalid pageNo"})
			return
		}
		pageNo = parsedPageNo
	}

	pageSize := DEFAULT_PAGE_SIZE
	pageSizeStr := c.Query("ps")
	if pageSizeStr != "" {
		parsedPageSize, err := strconv.ParseInt(pageSizeStr, 10, 64)
		if err != nil || parsedPageSize <= 0 {
			c.JSON(400, gin.H{"error": "invalid pageSize"})
			return
		}
		pageSize = parsedPageSize
	}

	count, err := store.GetCount(c, "target_groups", EMPTY_FILTER)
	if err != nil {
		slog.Error("failed to get target group count", "error", err)
		c.JSON(500, gin.H{"error": "internal server error"})
		return
	}

	grpLst, err := store.FindWithSortByPage[TargetGrp](c, "target_groups", EMPTY_FILTER, bson.D{
		{Key: "updateTimestamp", Value: -1},
		{Key: "_id", Value: -1},
	}, pageNo, pageSize)

	if err != nil {
		slog.Error("failed to get target groups", "error", err)
		c.JSON(500, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(200, gin.H{"msg": "success", "code": 200, "data": map[string]any{
		"total": count,
		"lst":   grpLst,
	}})
}

func SaveTargetGrp(ctx *gin.Context) {
	body, err := ctx.GetRawData()
	if err != nil {
		slog.Error("failed to read request body", "error", err)
		ctx.JSON(400, gin.H{"error": "read body failed"})
		return
	}
	var targetGrp = new(TargetGrp)
	err = json.Unmarshal(body, targetGrp)
	if err != nil {
		slog.Error("failed to unmarshal target group", "error", err)
		ctx.JSON(400, gin.H{"error": "invalid request body"})
		return
	}
	targetGrp.CreateTimestamp = time.Now().UnixMilli()
	targetGrp.UpdateTimestamp = time.Now().UnixMilli()
	slog.Info("body:", "TargetGroup.Name", targetGrp.Name, "TargetGroup.Identity", targetGrp.Identity, "TargetGroup.CreateTimestamp", targetGrp.CreateTimestamp, "TargetGroup.UpdateTimestamp", targetGrp.UpdateTimestamp)

	if err := store.InsertOne(ctx, "target_groups", targetGrp); err != nil {
		slog.Error("failed to save target group into store", "error", err)
		ctx.JSON(500, gin.H{"error": "save target group failed"})
		return
	}

	ctx.JSON(200, gin.H{"msg": "target group saved successfully", "code": 200, "data": targetGrp})

}

func DeleteTargetGrp(ctx *gin.Context) {
	objId := ctx.Query("objId")
	if objId == "" {
		ctx.JSON(400, gin.H{"error": "missing objId"})
		return
	}
	objID, err := bson.ObjectIDFromHex(objId)
	if err != nil {
		ctx.JSON(400, gin.H{"error": "invalid objId"})
		return
	}
	result, err := store.DeleteMany(ctx, "target_groups", bson.M{"_id": objID})
	if err != nil {
		slog.Error("failed to delete target group", "error", err)
		ctx.JSON(500, gin.H{"error": "delete target group failed"})
		return
	}

	ctx.JSON(200, gin.H{"msg": "target group deleted successfully", "code": 200, "data": result})
}

func QueryTargetByPage(c *gin.Context) {
	pageNo := int64(1)
	pageNoStr := c.Query("pn")
	if pageNoStr != "" {
		parsedPageNo, err := strconv.ParseInt(pageNoStr, 10, 64)
		if err != nil || parsedPageNo <= 0 {
			c.JSON(400, gin.H{"error": "invalid pageNo"})
			return
		}
		pageNo = parsedPageNo
	}

	pageSize := DEFAULT_PAGE_SIZE
	pageSizeStr := c.Query("ps")
	if pageSizeStr != "" {
		parsedPageSize, err := strconv.ParseInt(pageSizeStr, 10, 64)
		if err != nil || parsedPageSize <= 0 {
			c.JSON(400, gin.H{"error": "invalid pageSize"})
			return
		}
		pageSize = parsedPageSize
	}

	count, err := store.GetCount(c, "targets", EMPTY_FILTER)
	if err != nil {
		slog.Error("failed to get target count", "error", err)
		c.JSON(500, gin.H{"error": "internal server error"})
		return
	}

	populateTargetGroup := false
	populateStr := c.Query("populate")
	if populateStr != "" {
		parsedPopulate, err := strconv.ParseBool(populateStr)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid populate"})
			return
		}
		populateTargetGroup = parsedPopulate
	}

	if populateTargetGroup {
		skip := (pageNo - 1) * pageSize
		pipeline := bson.A{
			bson.D{{Key: "$sort", Value: bson.D{
				{Key: "updateTimestamp", Value: -1},
				{Key: "_id", Value: -1},
			}}},
			bson.D{{Key: "$skip", Value: skip}},
			bson.D{{Key: "$limit", Value: pageSize}},
			bson.D{{Key: "$lookup", Value: bson.D{
				{Key: "from", Value: "target_groups"},
				{Key: "localField", Value: "target_group_ids"},
				{Key: "foreignField", Value: "_id"},
				{Key: "as", Value: "targetGroups"},
			}}},
		}

		targetLst, err := store.Aggregate[Target](c, "targets", pipeline)
		if err != nil {
			slog.Error("failed to get targets with lookup", "error", err)
			c.JSON(500, gin.H{"error": "internal server error"})
			return
		}

		c.JSON(200, gin.H{"msg": "success", "code": 200, "data": map[string]any{
			"total": count,
			"lst":   targetLst,
		}})
		return
	}

	targetLst, err := store.FindWithSortByPage[Target](c, "targets", EMPTY_FILTER, bson.D{
		{Key: "updateTimestamp", Value: -1},
		{Key: "_id", Value: -1},
	}, pageNo, pageSize)

	if err != nil {
		slog.Error("failed to get targets", "error", err)
		c.JSON(500, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(200, gin.H{"msg": "success", "code": 200, "data": map[string]any{
		"total": count,
		"lst":   targetLst,
	}})
}

func SaveTarget(ctx *gin.Context) {
	body, err := ctx.GetRawData()
	if err != nil {
		slog.Error("failed to read request body", "error", err)
		ctx.JSON(400, gin.H{"error": "read body failed"})
		return
	}

	var payload = new(TargetPayload)
	err = json.Unmarshal(body, payload)
	if err != nil {
		slog.Error("failed to unmarshal target", "error", err)
		ctx.JSON(400, gin.H{"error": "invalid request body"})
		return
	}

	targetGroupIDs, err := parseTargetGroupIDs(payload.TargetGroupIDs)
	if err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	target := &Target{
		TargetID:       payload.TargetID,
		TargetName:     payload.TargetName,
		TargetCategory: payload.TargetCategory,
		TargetGroupIDs: targetGroupIDs,
	}

	if target.TargetID == "" || target.TargetName == "" {
		ctx.JSON(400, gin.H{"error": "targetId and targetName are required"})
		return
	}

	if target.TargetCategory != "Linux" {
		ctx.JSON(400, gin.H{"error": "invalid targetCategory"})
		return
	}

	if err := validateTargetGroupIDs(ctx, target.TargetGroupIDs); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	now := time.Now().UnixMilli()
	target.CreateTimestamp = now
	target.UpdateTimestamp = now
	target.TargetGroups = nil

	if err := store.InsertOne(ctx, "targets", target); err != nil {
		slog.Error("failed to save target into store", "error", err)
		ctx.JSON(500, gin.H{"error": "save target failed"})
		return
	}

	ctx.JSON(200, gin.H{"msg": "target saved successfully", "code": 200, "data": target})
}

func UpdateTarget(ctx *gin.Context) {
	objId := ctx.Query("objId")
	if objId == "" {
		ctx.JSON(400, gin.H{"error": "missing objId"})
		return
	}

	objID, err := bson.ObjectIDFromHex(objId)
	if err != nil {
		ctx.JSON(400, gin.H{"error": "invalid objId"})
		return
	}

	body, err := ctx.GetRawData()
	if err != nil {
		slog.Error("failed to read request body", "error", err)
		ctx.JSON(400, gin.H{"error": "read body failed"})
		return
	}

	var payload = new(TargetPayload)
	err = json.Unmarshal(body, payload)
	if err != nil {
		slog.Error("failed to unmarshal target", "error", err)
		ctx.JSON(400, gin.H{"error": "invalid request body"})
		return
	}

	targetGroupIDs, err := parseTargetGroupIDs(payload.TargetGroupIDs)
	if err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	target := &Target{
		TargetID:       payload.TargetID,
		TargetName:     payload.TargetName,
		TargetCategory: payload.TargetCategory,
		TargetGroupIDs: targetGroupIDs,
	}

	if target.TargetID == "" || target.TargetName == "" {
		ctx.JSON(400, gin.H{"error": "targetId and targetName are required"})
		return
	}

	if target.TargetCategory != "Linux" {
		ctx.JSON(400, gin.H{"error": "invalid targetCategory"})
		return
	}

	if err := validateTargetGroupIDs(ctx, target.TargetGroupIDs); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	updateDoc := bson.M{
		"$set": bson.M{
			"targetId":         target.TargetID,
			"targetName":       target.TargetName,
			"targetCategory":   target.TargetCategory,
			"target_group_ids": target.TargetGroupIDs,
			"updateTimestamp":  time.Now().UnixMilli(),
		},
	}

	modified, err := store.UpdateOne(ctx, "targets", bson.M{"_id": objID}, updateDoc)
	if err != nil {
		slog.Error("failed to update target", "error", err)
		ctx.JSON(500, gin.H{"error": "update target failed"})
		return
	}

	ctx.JSON(200, gin.H{"msg": "target updated successfully", "code": 200, "data": modified})
}

func DeleteTarget(ctx *gin.Context) {
	objId := ctx.Query("objId")
	if objId == "" {
		ctx.JSON(400, gin.H{"error": "missing objId"})
		return
	}

	objID, err := bson.ObjectIDFromHex(objId)
	if err != nil {
		ctx.JSON(400, gin.H{"error": "invalid objId"})
		return
	}

	result, err := store.DeleteMany(ctx, "targets", bson.M{"_id": objID})
	if err != nil {
		slog.Error("failed to delete target", "error", err)
		ctx.JSON(500, gin.H{"error": "delete target failed"})
		return
	}

	ctx.JSON(200, gin.H{"msg": "target deleted successfully", "code": 200, "data": result})
}

func parseTargetGroupIDs(rawIDs []string) ([]bson.ObjectID, error) {
	if len(rawIDs) == 0 {
		return nil, errors.New("target_group_ids is required")
	}

	seen := make(map[string]struct{}, len(rawIDs))
	groupIDs := make([]bson.ObjectID, 0, len(rawIDs))
	for _, rawID := range rawIDs {
		if rawID == "" {
			return nil, errors.New("target_group_ids contains empty value")
		}
		if _, exists := seen[rawID]; exists {
			continue
		}
		objID, err := bson.ObjectIDFromHex(rawID)
		if err != nil {
			return nil, errors.New("invalid target_group_ids")
		}
		seen[rawID] = struct{}{}
		groupIDs = append(groupIDs, objID)
	}

	return groupIDs, nil
}

func validateTargetGroupIDs(ctx *gin.Context, targetGroupIDs []bson.ObjectID) error {
	if len(targetGroupIDs) == 0 {
		return errors.New("target_group_ids is required")
	}

	count, err := store.GetCount(ctx, "target_groups", bson.M{"_id": bson.M{"$in": targetGroupIDs}})
	if err != nil {
		return errors.New("failed to validate target_group_ids")
	}

	if count != int64(len(targetGroupIDs)) {
		return errors.New("one or more target_group_ids do not exist")
	}

	return nil
}
