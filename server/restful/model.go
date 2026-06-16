package restful

import "go.mongodb.org/mongo-driver/v2/bson"

type TargetGrp struct {
	ID              bson.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Identity        string        `json:"identity" bson:"identity"`
	Name            string        `json:"name" bson:"name"`
	CreateTimestamp int64         `json:"createTimestamp,omitempty" bson:"createTimestamp,omitempty"`
	UpdateTimestamp int64         `json:"updateTimestamp,omitempty" bson:"updateTimestamp,omitempty"`
}

type Target struct {
	ID              bson.ObjectID   `json:"id,omitempty" bson:"_id,omitempty"`
	TargetID        string          `json:"targetId" bson:"targetId"`
	TargetName      string          `json:"targetName" bson:"targetName"`
	TargetCategory  string          `json:"targetCategory" bson:"targetCategory"`
	TargetGroupIDs  []bson.ObjectID `json:"target_group_ids" bson:"target_group_ids"`
	TargetGroups    []TargetGrp     `json:"targetGroups,omitempty" bson:"targetGroups,omitempty"`
	CreateTimestamp int64           `json:"createTimestamp,omitempty" bson:"createTimestamp,omitempty"`
	UpdateTimestamp int64           `json:"updateTimestamp,omitempty" bson:"updateTimestamp,omitempty"`
}
