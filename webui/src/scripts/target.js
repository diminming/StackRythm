import { instance as request } from './requests';

export class Target {
    constructor(targetId, targetName, targetCategory = '', groups = []) {
        this.targetId = targetId;
        this.targetName = targetName;
        this.targetCategory = targetCategory;
        this.groups = groups;
    }

    getTargetGroupIDs() {
        return (this.groups || []).map((item) => item.id);
    }

    create() {
        return new Promise((resolve, reject) => {
            request({
                method: 'post',
                url: '/target',
                data: {
                    targetId: this.targetId,
                    targetName: this.targetName,
                    targetCategory: this.targetCategory,
                    target_group_ids: this.getTargetGroupIDs(),
                }
            }).then(response => {
                resolve(response.data);
            }).catch(error => {
                reject(error);
            });
        });
    }

    update(objId) {
        return new Promise((resolve, reject) => {
            request({
                method: 'put',
                url: '/target',
                params: {
                    objId: objId,
                },
                data: {
                    targetId: this.targetId,
                    targetName: this.targetName,
                    targetCategory: this.targetCategory,
                    target_group_ids: this.getTargetGroupIDs(),
                }
            }).then(response => {
                resolve(response.data);
            }).catch(error => {
                reject(error);
            });
        });
    }

    static queryByPage(page, pageSize, populate = false) {
        return new Promise((resolve, reject) => {
            request({
                method: 'get',
                url: '/target',
                params: {
                    pn: page,
                    ps: pageSize,
                    populate: populate
                }
            }).then(response => {
                resolve(response.data);
            }).catch(error => {
                reject(error);
            });
        });
    }

    static delete(objId) {
        return new Promise((resolve, reject) => {
            request({
                method: 'delete',
                url: '/target',
                params: {
                    objId: objId
                }
            }).then(response => {
                resolve(response.data);
            }).catch(error => {
                reject(error);
            });
        });
    }
}
