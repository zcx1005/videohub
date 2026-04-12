import { defineStore } from 'pinia';
import * as echarts from 'echarts';
import { option } from './driversData';
import { postRequest } from '@/api';

// 👉 定义后端返回类型，彻底解决 TS 报错
interface ApiResponse {
    code: number;
    msg: string;
    data: {
        strong?: {
            usedPercent: number;
            path: string;
            fstype: string;
            total: number;
            free: number;
            used: number;
            inodesTotal: number;
            inodesUsed: number;
            inodesFree: number;
            inodesUsedPercent: number;
        };
        recode?: boolean;
        list?: any[];
    };
}

export const dashboard = defineStore('dashboard',{
    state: () => {
        return {
            optionData: option,
            strongData:{
                path: "",
                fstype: "",
                total: 0,
                free: 0,
                used: 0,
                usedPercent: 0,
                inodesTotal: 0,
                inodesUsed: 0,
                inodesFree: 0,
                inodesUsedPercent: 0
            },
            logsData:[],
            usePercent:0,
            isSecondSwitch:false,
        };
    },
    actions: {
        async getStrongInfo(){
            // 👉 给 res 指定类型，报错消失
            const res = await postRequest('/admin/get/strong','') as ApiResponse;
            this.usePercent = Math.round(res.data.strong?.usedPercent || 0)
            this.strongData = res.data.strong || this.strongData
            this.draw()
        },
        async getReCodeInfo(){
            const res = await postRequest('/admin/get/recode','') as ApiResponse;
            this.isSecondSwitch = res.data.recode || false
        },
        async changeReCodeInfo(e: any){
            let json = { re_code: parseInt(e) }
            let alert: any = {}
            const res = await postRequest('/admin/change/recode',json) as ApiResponse;
            switch (res.code) {
                case 201:
                    alert = { type:1, data:'修改途中出现异常' }
                    break
                case 200:
                    alert = { type:2, data:'修改成功' }
                    break
                default:
                    alert = { type:3, data: res.msg || '操作失败' }
            }
            return alert
        },
        draw() {
            const domMap = document.getElementById('drivesData')
            if (!domMap) return; // 👉 修复 dom 为空报错

            domMap.removeAttribute("_echarts_instance_");
            const myChart = echarts.init(domMap)
            this.optionData.series[0].max = 100
            this.optionData.series[0].data[0].value = this.usePercent
            myChart.clear()
            myChart.setOption(this.optionData,true)
        },
        async getLoginLogs(){
            const res = await postRequest('/admin/get/login/logs','') as ApiResponse;
            this.logsData = res.data.list || []
        },
        async deleteLogs(){
            let alert: any = {}
            const res = await postRequest('/admin/clean/login/logs','') as ApiResponse;
            switch (res.code) {
                case 200:
                    alert = { type:1, data: res.msg || '清空成功' }
                    break
                default:
                    alert = { type:2, data: res.msg || '操作失败' }
            }
            this.getLoginLogs()
            return alert
        },
    },
    getters: {

    }
})