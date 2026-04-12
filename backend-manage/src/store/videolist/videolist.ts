import { defineStore } from 'pinia';
import { postRequest } from '@/api';
import config from '@/api/config';

// 定义接口返回类型，解决所有 TS 报错
interface ApiResponse {
    code: number;
    msg: string;
    data?: {
        list?: any[];
        count?: number;
    };
}

export const videoList = defineStore('videoList',{
    state: () => {
        return {
            coverUrl: config.baseUrl.url,
            listData:[],
            itemData: [],
            pageListData:[{item:'10条/每页',key:10},{item:'20条/每页',key:20},{item:'50条/每页',key:50},{item:'100/条每页',key:100}],
            pageSize: 10,
            pageAll: 1,
            curPage:1,
            editForm:{},
            form: {
                vid: '',
                detail:'',
                cid: '',
            },
            multData:[],
            multSite:0,
            multLength:0,
            selectCid:'',
            editBoxShow:false,
            editMultBoxShow:false,
            funcSite:0,
            imgViewSrc:'',
            showImgView:false,
        };
    },
    actions: {
        async getVideoData(vid: any, cid: any, detail: any, page: any, size: any){
            this.funcSite = 0
            let json = {
                "vid": String(vid),
                "cid": parseInt(cid),
                "detail": String(detail),
                "page": parseInt(page),
                "size": parseInt(size)
            }
            const res = await postRequest('/admin/search/video/list',json) as ApiResponse;
            this.listData = res.data?.list || []
            if(res.data?.count != 0){
                this.pageAll = Math.ceil(Number(res.data?.count || 0) / Number(this.pageSize))
            }
        },
        async getNoCidVideoData(page: any, size: any){
            this.funcSite = 1
            let json = {
                "page": parseInt(page),
                "size": parseInt(size)
            }
            const res = await postRequest('/admin/search/video/nocid/list',json) as ApiResponse;
            this.listData = res.data?.list || []
            if(res.data?.count != 0){
                this.pageAll = Math.ceil(Number(res.data?.count || 0) / Number(this.pageSize))
            }
        },
        async getClassData(){
            const res = await postRequest('/class/list','') as ApiResponse;
            this.itemData = res.data || []
        },
        editFunc(data: any){
            let temp = JSON.parse(JSON.stringify(data))
            this.editForm=temp
            this.editBoxShow=true
        },
        closeEditBox(){
            this.editBoxShow=false
        },
        openEditMultFunc(){
            this.multSite = 0
            this.editMultBoxShow=true
            this.editForm = this.multData[this.multSite]
        },
        async editSure(){
            let json = {
                vid: parseInt(this.editForm.vid || 0),
                detail: String(this.editForm.detail),
                cid: parseInt(this.editForm.cid || 0),
            }
            let alert: any = {}
            const res = await postRequest('/admin/edit/video/information',json) as ApiResponse;
            switch (res.code) {
                case 201:
                    alert = {'type':1,'data':'修改途中出现异常'}
                    break
                case 200:
                    alert = {'type':2,'data': '修改信息成功'}
                    break
                default:
                    alert = {'type':3,'data': res.msg || '操作失败'}
            }
            this.resFushNotClass()
            return alert
        },
        async editMultSure(){
            let json = {
                vid: parseInt(this.editForm.vid || 0),
                detail: String(this.editForm.detail),
                cid: parseInt(this.editForm.cid || 0),
            }
            let alert: any = {}
            const res = await postRequest('/admin/edit/video/information',json) as ApiResponse;
            switch (res.code) {
                case 201:
                    alert = {'type':1,'data':'修改途中出现异常'}
                    break
                case 200:
                    alert = {'type':2,'data': '修改信息成功'}
                    break
                default:
                    alert = {'type':3,'data': res.msg || '操作失败'}
            }
            return alert
        },
        editMultNextFunc(){
            this.multSite ++
            this.editForm = this.multData[this.multSite]
        },
        closeMultEditBox(){
            this.editMultBoxShow=false
        },
        async deleteMultFunc(){
            let array: any[] = []
            for (let index = 0; index < this.multData.length; index++) {
                const element = this.multData[index];
                let temp = {'vid':element.vid}
                array.push(temp)
            }
            let json = {'group': array}
            let alert: any = {}
            const res = await postRequest('/admin/delete/group/video/information',json) as ApiResponse;
            switch (res.code) {
                case 201:
                    alert = {'type':1,'data':'批量删除途中出现异常'}
                    break
                case 200:
                    alert = {'type':2,'data': '批量删除成功'}
                    break
                default:
                    alert = {'type':3,'data': res.msg || '操作失败'}
            }
            this.resFushNotClass()
            return alert
        },
        async deleteFunc(e: any){
            let json = {'vid': e}
            let alert: any = {}
            const res = await postRequest('/admin/delete/video/information',json) as ApiResponse;
            switch (res.code) {
                case 201:
                    alert = {'type':1,'data':'删除途中出现异常'}
                    break
                case 200:
                    alert = {'type':2,'data': '删除该视频成功'}
                    break
                default:
                    alert = {'type':3,'data': res.msg || '操作失败'}
            }
            this.resFushNotClass()
            return alert
        },
        multSelect(e: any){
            let temp = JSON.parse(JSON.stringify(e));
            this.multData = temp
            this.multLength = this.multData.length-1
        },
        clickSelect(e: any) {
            console.log(e)
        },
        resetSearch(){
            this.form= {
                vid: '',
                detail:'',
                cid: '',
            }
        },
        goSeach(){
            this.curPage = 1
            this.getVideoData(this.form.vid,this.form.cid,this.form.detail,this.curPage,this.pageSize)
        },
        resFush(){
            this.curPage = 1
            if(this.funcSite == 0){
                this.getVideoData(this.form.vid,this.form.cid,this.form.detail,this.curPage,this.pageSize)
            }else{
                this.getNoCidVideoData(this.curPage,this.pageSize)
            }
            this.getClassData()
        },
        resFushNotClass(){
            if(this.funcSite == 0){
                this.getVideoData(this.form.vid,this.form.cid,this.form.detail,this.curPage,this.pageSize)
            }else{
                this.getNoCidVideoData(this.curPage,this.pageSize)
            }
        },
        async batchCid(){
            let array: any[] = []
            for (let index = 0; index < this.multData.length; index++) {
                const element = this.multData[index];
                let temp = {'vid':element.vid}
                array.push(temp)
            }
            let json = {'cid': parseInt(this.selectCid || 0),'group': array}
            let alert: any = {}
            const res = await postRequest('/admin/edit/group/video/information',json) as ApiResponse;
            switch (res.code) {
                case 201:
                    alert = {'type':1,'data':'批量修改视频分类途中出现异常'}
                    break
                case 200:
                    alert = {'type':2,'data': '批量修改视频分类成功'}
                    break
                default:
                    alert = {'type':3,'data': res.msg || '操作失败'}
            }
            this.resFushNotClass()
            return alert
        },
        goWhere(e: any){
            this.curPage = parseInt(e.where)
            if(this.funcSite == 0){
                this.getVideoData(this.form.vid,this.form.cid,this.form.detail,this.curPage,this.pageSize)
            }else{
                this.getNoCidVideoData(this.curPage,this.pageSize)
            }
        },
        onPage(e: any){
            this.curPage = parseInt(e)
            if(this.funcSite == 0){
                this.getVideoData(this.form.vid,this.form.cid,this.form.detail,this.curPage,this.pageSize)
            }else{
                this.getNoCidVideoData(this.curPage,this.pageSize)
            }
        },
        pageMore(){
            if(this.funcSite == 0){
                this.getVideoData(this.form.vid,this.form.cid,this.form.detail,this.curPage,this.pageSize)
            }else{
                this.getNoCidVideoData(this.curPage,this.pageSize)
            }
        },
        retClassTag(cid: any){
            let name = this.itemData.filter((item)=>{
                if(item.cid == cid){
                    return item.classname
                }
            })
            if(name[0]==null){
                return ''
            }
            return name[0].classname
        },
        viewImg(e: any){
            this.showImgView=true
            this.imgViewSrc=e
        },
    },
    getters: {

    }
})