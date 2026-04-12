<!--视频播放页-->

<template>
    <div class="main-box">
		<Headers @go="goHeader" :nosearch="true" :nocollect="true"></Headers>
        <VH-Dialog v-if="showDlialog" @close="showDlialog=false">
			<VH-Infomation v-if="dialogBox==1"></VH-Infomation>
			<VH-Upload v-if="dialogBox==2"></VH-Upload>
		</VH-Dialog>
        <div class="video-box">
            <!-- 视频处理状态提示 -->
            <div v-if="videoStatus === 0 || videoStatus === 1" class="video-processing">
                <div class="processing-icon">⏳</div>
                <p v-if="videoStatus === 0">视频上传中...</p>
                <p v-if="videoStatus === 1">视频处理中，请稍候...</p>
                <p class="processing-hint">视频正在转码为多种清晰度，完成后即可播放</p>
            </div>
            
            <!-- 处理失败提示 -->
            <div v-else-if="videoStatus === 3" class="video-error">
                <div class="error-icon">❌</div>
                <p>视频处理失败</p>
                <p class="error-hint">请联系管理员或重新上传</p>
            </div>
            
            <!-- HLS 播放器 -->
            <video 
                v-else
                ref="videoPlayer"
                class="video" 
                :poster="coverUrl"
                preload="auto" 
                controls="controls"
            ></video>
            
            <div class="video-info">
                <p @mouseenter="showText=true" @mouseleave="showText=false" :class="showText ? 'video-title':'video-title hidde-tex'">{{videoname}}</p>
                
                <!-- 清晰度选择器 -->
                <div v-if="qualities.length > 0" class="quality-selector">
                    <select v-model="currentQuality" @change="changeQuality">
                        <option v-for="q in qualities" :key="q" :value="q">{{ q }}</option>
                    </select>
                </div>
                
                <span v-if="relationId==0" title="添加到收藏" @click="addRelation" class="collect iconfont icon-shoucang-shoucang">收藏</span>
                <span v-if="relationId!=0" title="取消收藏" @click="removeRelation" class="iscollect iconfont icon-shoucang-shoucang"><p>已收藏</p></span>
            </div>
        </div>
        <AlertMsg ref="AlertMsg"></AlertMsg>
    </div>
</template>

<script>
import VHInfomation from '@/components/VH-Infomation/VH-Infomation.vue';
import VHUpload from '@/components/VH-Upload/VH-Upload.vue';
import config from '@/api/config';
import { postRequest, getRequest } from '@/api';
import Hls from 'hls.js';

export default {
    name: 'vh-video',
    components:{
		VHInfomation,
		VHUpload,
	},
    data () {
        return {
            showText:false,
            vid:null,
            showDlialog:false,
			dialogBox:1,
            videoUrl:'',
            videoData:null,
            videoname:'',
            relationId:0,
            // HLS 相关
            hls: null,
            videoStatus: 2, // 0=上传中, 1=处理中, 2=完成, 3=失败
            qualities: [],
            currentQuality: '',
            masterUrl: '',
            coverUrl: '',
            statusCheckTimer: null,
        }
    },
    created() {
        document.title =' VideoHub - 正在观看视频 ~';
        this.vid = this.$route.query.vid
        this.coverUrl = config.baseUrl.url + '/file/cover/' + this.vid + '.png'
        this.getVideoInfo()
        this.getIsRelation()
        this.checkVideoStatus()
    },
    beforeUnmount() {
        // 清理 HLS 实例
        if (this.hls) {
            this.hls.destroy()
            this.hls = null
        }
        // 清理定时器
        if (this.statusCheckTimer) {
            clearInterval(this.statusCheckTimer)
        }
    },
    methods:{
        goHeader(e){
			if(e.where == 'info'){
				this.dialogBox = 1
				this.showDlialog=true
			}else if(e.where == 'upload'){
				this.dialogBox = 2
				this.showDlialog=true
			}else if(e.where == 'loginout'){
                this.$cookies.remove('origin')
                this.$router.push({ path: '/login' })
			}
		},
        
        // 检查视频处理状态
        checkVideoStatus() {
            getRequest('/chunk/status?vid=' + this.vid).then(res => {
                if (res.code === 200) {
                    this.videoStatus = res.data.status
                    
                    if (this.videoStatus === 2) {
                        // 处理完成，获取 HLS 信息并初始化播放器
                        this.getHLSInfo()
                        // 清除定时器
                        if (this.statusCheckTimer) {
                            clearInterval(this.statusCheckTimer)
                        }
                    } else if (this.videoStatus === 0 || this.videoStatus === 1) {
                        // 还在处理中，定时轮询
                        if (!this.statusCheckTimer) {
                            this.statusCheckTimer = setInterval(() => {
                                this.checkVideoStatus()
                            }, 5000) // 每5秒检查一次
                        }
                    }
                } else {
                    // 兼容旧版本，直接使用 mp4 播放
                    this.fallbackToMp4()
                }
            }).catch(() => {
                // 接口不存在，使用旧版 mp4 播放
                this.fallbackToMp4()
            })
        },
        
        // 获取 HLS 播放信息
        getHLSInfo() {
            getRequest('/chunk/hls?vid=' + this.vid).then(res => {
                if (res.code === 200) {
                    this.masterUrl = config.baseUrl.url + res.data.masterUrl
                    this.qualities = res.data.qualities || []
                    if (this.qualities.length > 0) {
                        this.currentQuality = this.qualities[0]
                    }
                    this.$nextTick(() => {
                        this.initHLSPlayer()
                    })
                } else {
                    this.fallbackToMp4()
                }
            }).catch(() => {
                this.fallbackToMp4()
            })
        },
        
        // 初始化 HLS 播放器
        initHLSPlayer() {
            const video = this.$refs.videoPlayer
            if (!video) return
            
            if (Hls.isSupported()) {
                // 使用 hls.js
                this.hls = new Hls({
                    // 配置项
                    maxBufferLength: 30,
                    maxMaxBufferLength: 60,
                })
                
                this.hls.loadSource(this.masterUrl)
                this.hls.attachMedia(video)
                
                this.hls.on(Hls.Events.MANIFEST_PARSED, () => {
                    console.log('HLS manifest loaded, qualities:', this.hls.levels)
                    // 更新可用清晰度列表
                    if (this.hls.levels && this.hls.levels.length > 0) {
                        this.qualities = this.hls.levels.map((level, index) => {
                            return level.height + 'p'
                        })
                    }
                })
                
                this.hls.on(Hls.Events.ERROR, (event, data) => {
                    console.error('HLS error:', data)
                    if (data.fatal) {
                        switch (data.type) {
                            case Hls.ErrorTypes.NETWORK_ERROR:
                                console.log('Network error, trying to recover...')
                                this.hls.startLoad()
                                break
                            case Hls.ErrorTypes.MEDIA_ERROR:
                                console.log('Media error, trying to recover...')
                                this.hls.recoverMediaError()
                                break
                            default:
                                // 无法恢复，回退到 mp4
                                this.fallbackToMp4()
                                break
                        }
                    }
                })
            } else if (video.canPlayType('application/vnd.apple.mpegurl')) {
                // Safari 原生支持 HLS
                video.src = this.masterUrl
            } else {
                // 不支持 HLS，回退到 mp4
                this.fallbackToMp4()
            }
        },
        
        // 切换清晰度
        changeQuality() {
            if (!this.hls || !this.hls.levels) return
            
            const targetHeight = parseInt(this.currentQuality)
            const levelIndex = this.hls.levels.findIndex(level => level.height === targetHeight)
            
            if (levelIndex !== -1) {
                this.hls.currentLevel = levelIndex
                console.log('Switched to quality:', this.currentQuality)
            }
        },
        
        // 回退到 mp4 播放
        fallbackToMp4() {
            this.videoStatus = 2 // 标记为完成状态以显示播放器
            this.$nextTick(() => {
                const video = this.$refs.videoPlayer
                if (video) {
                    video.src = config.baseUrl.url + '/file/video/' + this.vid + '.mp4'
                }
            })
        },
        
        getVideoInfo(){
            let json ={ 'vid': parseInt(this.vid) }
            postRequest('/watch/find',json).then(res => {
                this.videoData=res.data.list
                this.videoname = this.videoData.detail
                postRequest('/watch/plus',json).then(res => {
                   
                })
            })
        },
        getIsRelation(){
            let json ={ 'vid': parseInt(this.vid) }
            postRequest('/relation/is',json).then(res => {
                this.relationId=res.data.relation
            })
        },
        addRelation(){
            let json ={ 'vid': parseInt(this.vid) }
            postRequest('/relation/add',json).then(res => {
                this.relationId=res.data.relation
                switch (res.code) {
                    case 201:
                        this.$refs.AlertMsg.addMsg(
                            2,"你已经收藏过该视频")
                        break
                    case 202:
                        this.$refs.AlertMsg.addMsg(
                            2,"在添加收藏时产生了未知的异常"
                        )
                        break
                    case 200:
                        this.$refs.AlertMsg.addMsg(
                            1,"收藏视频成功"
                        )
                        this.relationId = res.data.relation
                        break
                    default:
                        this.$refs.AlertMsg.addMsg(
                            2,"未知错误："+res.msg
                        )
                }
            })
        },
        removeRelation(){
            let json ={ 'vid': parseInt(this.vid) }
            postRequest('/relation/delete',json).then(res => {
                 switch (res.code) {
                    case 201:
                        this.$refs.AlertMsg.addMsg(
                            2,"在删除收藏时产生了未知的异常")
                        break
                    case 200:
                        this.$refs.AlertMsg.addMsg(
                            1,"取消收藏视频成功"
                        )
                        this.relationId = 0
                        break
                    default:
                        this.$refs.AlertMsg.addMsg(
                            2,"未知错误："+res.msg
                        )
                }
            })
        },
    },
}
</script>

<style  scoped>
@import '../../assets/css/video.css';

.video-processing, .video-error {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 400px;
    background-color: #1a1a1a;
    border-radius: 8px;
    color: #fff;
}

.processing-icon, .error-icon {
    font-size: 48px;
    margin-bottom: 20px;
}

.processing-hint, .error-hint {
    font-size: 14px;
    color: #888;
    margin-top: 10px;
}

.quality-selector {
    margin-left: 20px;
}

.quality-selector select {
    padding: 5px 10px;
    border-radius: 4px;
    border: 1px solid #ddd;
    background-color: #fff;
    cursor: pointer;
}

.quality-selector select:hover {
    border-color: #409eff;
}
</style>
