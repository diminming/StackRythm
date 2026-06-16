import { instance as request } from './requests';

export class TargetGroup {
    constructor(name, identity) {
        this.name = name;
        this.identity = identity;
    }

    create() {
        return new Promise((resolve, reject) => {
            request({
                method: 'post',
                url: '/targetGrp',
                data: {
                    name: this.name,
                    identity: this.identity
                }
            }).then(response => {
                resolve(response.data);
            }).catch(error => {
                reject(error);
            });
        });
    }
    static queryByPage(page, pageSize) {
        return new Promise((resolve, reject) => {
            request({
                method: 'get',
                url: '/targetGrp',
                params: {
                    pn: page,
                    ps: pageSize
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
                url: '/targetGrp',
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

