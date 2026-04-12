import axios from 'axios'
import config from '@/api/config'
import router from '@/router'

const apiUrl = config.baseUrl.url
axios.defaults.timeout = 120000
axios.defaults.baseURL = apiUrl

// ✅ 请求拦截器 —— 只有登录后才自动加 Token（这才是正确写法）
axios.interceptors.request.use(config => {
    const originStr = localStorage.getItem('origin')
    if (originStr) {
        const origin = JSON.parse(originStr)
        if (origin.token) {
            config.headers.Authorization = 'Bearer ' + origin.token
        }
    }
    return config
})

// 响应拦截
axios.interceptors.response.use(res => {
    if (res.data.code && res.data.code < 106) {
        localStorage.removeItem('origin')
        router.push('/login')
    }
    return res
})

// get
export function get(url: any, params = {}) {
    return new Promise((resolve, reject) => {
        axios.get(url, { params })
            .then(res => resolve(res.data))
            .catch(err => reject(err))
    })
}

// post
export function post(url: any, data = {}) {
    return new Promise((resolve, reject) => {
        axios.post(url, data, {
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' }
        }).then(res => {
            resolve(res.data)
        }).catch(reject)
    })
}

// upload
export function upload(url: any, data = {}, onUploadProgress: any) {
    return new Promise((resolve, reject) => {
        axios.post(url, data, {
            onUploadProgress,
            headers: { 'Content-Type': 'multipart/form-data' }
        }).then(res => {
            resolve(res.data)
        }).catch(reject)
    })
}