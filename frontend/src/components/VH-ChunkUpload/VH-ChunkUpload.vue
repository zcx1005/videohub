<template>
  <div class="chunk-upload-box">
    <div class="chunk-upload-inner">
      <form class="top-bard" @submit.prevent="startUpload">
        <div class="user-box">
          <input
              type="text"
              v-model.trim="uploadForm.title"
              required
              autocomplete="off"
              @change="errForm.title = false"
          />
          <label>视频标题</label>
          <span v-if="errForm.title">
            <i class="col-ri-5 iconfont icon-cuowu1"></i>
            <p>{{ errForm.titlemsg }}</p>
          </span>
        </div>

        <div class="video-area">
          <VH-Select
              width="220"
              @change="selectClass"
              :curData="curData"
              :itemData="itemData"
              label="classname"
              vhKey="cid"
          />
        </div>
      </form>

      <div class="preview-box" v-if="videoPreviewUrl">
        <video :src="videoPreviewUrl" controls preload="metadata"></video>
      </div>

      <div>
        <div class="file-box">
          <p>{{ filename || '未选择文件' }}</p>
          <a href="javascript:;" class="file">
            选择文件
            <input type="file" id="chunkFile" @change="selectFile" accept=".mp4,video/mp4" />
          </a>
        </div>
      </div>

      <!-- 上传进度 -->
      <div v-if="isUploading" class="progress-box">
        <div class="progress-bar">
          <div class="progress-fill" :style="{ width: uploadProgress + '%' }"></div>
        </div>
        <div class="progress-text">
          <span>{{ uploadStatus }}</span>
          <span>{{ uploadProgress }}%</span>
        </div>
        <div class="progress-detail">
          已上传 {{ uploadedChunks }} / {{ totalChunks }} 个分片
        </div>
      </div>

      <button class="btn-m" :disabled="isUploading" @click="startUpload">
        {{ uploadButtonText }}
      </button>
    </div>

    <AlertMsg ref="AlertMsg"></AlertMsg>
  </div>
</template>

<script>
import { postRequest, uploadChunkRequest } from '@/api'
import VHSelect from "../VH-Select/VH-Select.vue";
import AlertMsg from "../AlertMsg/AlertMsg.vue";

const CHUNK_SIZE = 5 * 1024 * 1024; // 5MB per chunk

export default {
  name: 'VH-ChunkUpload',
  components: { AlertMsg, VHSelect },
  data() {
    return {
      uploadForm: {
        title: '',
        cid: 0,
      },
      errForm: {
        title: false,
        titlemsg: '',
      },
      curData: '选择视频投稿区',
      itemData: [],
      filename: '',
      selectedFile: null,
      videoPreviewUrl: '',
      isUploading: false,
      uploadProgress: 0,
      uploadStatus: '准备上传...',
      uploadedChunks: 0,
      totalChunks: 0,
      uploadId: '',
      vid: 0,
    }
  },
  computed: {
    uploadButtonText() {
      if (this.isUploading) {
        return this.uploadStatus
      }
      return '上传视频'
    }
  },
  created() {
    this.getClassData()
  },
  beforeUnmount() {
    if (this.videoPreviewUrl) {
      URL.revokeObjectURL(this.videoPreviewUrl)
    }
  },
  methods: {
    getClassData() {
      postRequest('/class/list', {})
          .then((res) => {
            if (res.code === 200) {
              this.itemData = Array.isArray(res.data) ? res.data : []
              return
            }
            this.$refs.AlertMsg.addMsg(2, '获取分类失败：' + res.msg)
          })
          .catch((err) => {
            this.$refs.AlertMsg.addMsg(2, '获取分类异常：' + err)
          })
    },

    selectClass(cid) {
      this.uploadForm.cid = cid
      const target = this.itemData.find((item) => item.cid === cid)
      this.curData = target ? target.classname : '选择视频投稿区'
    },

    selectFile(e) {
      const item = e.target.files && e.target.files[0]
      if (!item) return

      const ext = item.name.split('.').pop()?.toLowerCase()

      if (item.type !== 'video/mp4' && ext !== 'mp4') {
        this.$refs.AlertMsg.addMsg(2, '只能选择 mp4 视频文件')
        e.target.value = ''
        return
      }

      this.selectedFile = item
      this.filename = item.name

      if (this.videoPreviewUrl) {
        URL.revokeObjectURL(this.videoPreviewUrl)
      }
      this.videoPreviewUrl = URL.createObjectURL(item)
    },

    resetForm() {
      this.uploadForm = {
        title: '',
        cid: 0,
      }
      this.errForm = {
        title: false,
        titlemsg: '',
      }
      this.curData = '选择视频投稿区'
      this.filename = ''
      this.selectedFile = null
      this.uploadProgress = 0
      this.uploadedChunks = 0
      this.totalChunks = 0
      this.uploadId = ''
      this.vid = 0

      if (this.videoPreviewUrl) {
        URL.revokeObjectURL(this.videoPreviewUrl)
        this.videoPreviewUrl = ''
      }

      const fileInput = document.getElementById('chunkFile')
      if (fileInput) {
        fileInput.value = ''
      }
    },

    async startUpload() {
      // 参数校验
      if (this.uploadForm.title.length < 1) {
        this.errForm.titlemsg = '请输入视频标题'
        this.errForm.title = true
        return
      }

      if (!this.uploadForm.cid || this.uploadForm.cid <= 0) {
        this.$refs.AlertMsg.addMsg(2, '请选择视频分类')
        return
      }

      if (!this.selectedFile) {
        this.$refs.AlertMsg.addMsg(2, '请选择要上传的视频文件')
        return
      }

      this.isUploading = true
      this.uploadStatus = '初始化上传...'

      try {
        // 1. 初始化分片上传
        const fileSize = this.selectedFile.size
        this.totalChunks = Math.ceil(fileSize / CHUNK_SIZE)

        const initRes = await postRequest('/chunk/init', {
          filename: this.selectedFile.name,
          fileSize: fileSize,
          chunkSize: CHUNK_SIZE,
          chunkCount: this.totalChunks,
          detail: this.uploadForm.title,
          cid: this.uploadForm.cid,
        })

        if (initRes.code !== 200) {
          throw new Error(initRes.msg || '初始化上传失败')
        }

        this.uploadId = initRes.data.uploadId
        this.vid = initRes.data.vid

        // 2. 上传分片
        this.uploadStatus = '上传中...'
        await this.uploadChunks()

        // 3. 合并分片
        this.uploadStatus = '合并文件...'
        const mergeRes = await postRequest('/chunk/merge', {
          uploadId: this.uploadId,
        })

        if (mergeRes.code !== 200) {
          throw new Error(mergeRes.msg || '合并分片失败')
        }

        // 4. 上传成功
        this.uploadStatus = '处理中...'
        this.$refs.AlertMsg.addMsg(1, '上传成功！视频正在处理中，vid=' + this.vid)
        
        // 等待一会后刷新页面
        setTimeout(() => {
          this.resetForm()
          this.isUploading = false
          window.location.reload()
        }, 2000)

      } catch (err) {
        this.$refs.AlertMsg.addMsg(2, '上传失败：' + err.message)
        this.isUploading = false
        this.uploadStatus = '上传失败'
      }
    },

    async uploadChunks() {
      const file = this.selectedFile
      
      for (let i = 0; i < this.totalChunks; i++) {
        const start = i * CHUNK_SIZE
        const end = Math.min(start + CHUNK_SIZE, file.size)
        const chunk = file.slice(start, end)

        const formData = new FormData()
        formData.append('uploadId', this.uploadId)
        formData.append('chunkIndex', i.toString())
        formData.append('file', chunk)

        // 上传单个分片
        const res = await uploadChunkRequest('/chunk/upload', formData, (percent) => {
          // 计算总进度
          const chunkProgress = (i + percent / 100) / this.totalChunks * 100
          this.uploadProgress = Math.round(chunkProgress)
        })

        if (res.code !== 200) {
          throw new Error(`分片 ${i} 上传失败: ${res.msg}`)
        }

        this.uploadedChunks = i + 1
        this.uploadProgress = Math.round((this.uploadedChunks / this.totalChunks) * 100)
      }
    },
  },
}
</script>

<style scoped>
* {
  margin: 0;
  padding: 0;
}
video {
  width: 480px;
  height: 300px;
}
.chunk-upload-box {
  width: 100%;
  height: 100%;
  padding: 30px;
  box-sizing: border-box;
  background-color: #fff;
  border-radius: 8px;
}
.chunk-upload-inner {
  width: 100%;
  height: 100%;
  background-color: #fff;
  border-radius: 6px;
  box-shadow: 0 3px 12px rgb(0 36 153 / 6%);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-start;
  box-sizing: border-box;
  animation: showBoxUp 0.5s;
  user-select: none;
  padding-top: 30px;
}
.user-box {
  position: relative;
  display: flex;
  flex-direction: row;
  align-items: center;
  width: 250px;
}
.user-box input {
  width: 100%;
  padding: 10px 0;
  font-size: 16px;
  color: #000;
  margin-bottom: 30px;
  border: none;
  border-bottom: 1px solid #000;
  outline: none;
  background: transparent;
}
.user-box label {
  position: absolute;
  top: 0;
  left: 0;
  padding: 10px 0;
  font-size: 16px;
  color: #409eff;
  pointer-events: none;
  transition: 0.5s;
}
.user-box span {
  position: absolute;
  top: 0;
  right: 0;
  padding: 10px 0;
  font-size: 10px;
  color: #f2b988;
  pointer-events: none;
  transition: 0.5s;
  display: flex;
  align-items: center;
}
.user-box input:focus ~ label,
.user-box input:valid ~ label {
  top: -20px;
  left: 0;
  color: #f2b988;
  font-size: 12px;
}
.top-bard {
  display: flex;
  flex-direction: row;
  align-items: center;
}
@keyframes showBoxUp {
  0% {
    opacity: 0;
    transform: translateY(-5px);
  }
  100% {
    opacity: 1;
    transform: translateY(0px);
  }
}
.video-area {
  width: auto;
  padding: 0 0 30px;
  box-sizing: border-box;
  margin-left: 25px;
}
.preview-box {
  margin-top: 10px;
}
.file-box {
  display: flex;
  flex-direction: row;
  align-items: center;
  margin-top: 30px;
}
.file-box p {
  margin-right: 10px;
  max-width: 280px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.file {
  position: relative;
  display: inline-block;
  background-color: #409eff;
  border: 1px solid #2d55a6;
  border-radius: 4px;
  padding: 4px 12px;
  overflow: hidden;
  color: #fff;
  text-decoration: none;
  text-indent: 0;
  line-height: 30px;
}
.file input {
  position: absolute;
  font-size: 100px;
  right: 0;
  top: 0;
  opacity: 0;
}
.file:hover {
  background: #aadffd;
  border-color: #78c3f3;
  color: #fff;
  text-decoration: none;
}
#chunkFile {
  cursor: pointer;
}
.btn-m {
  margin-top: 30px;
  margin-left: 11px;
  width: 120px;
  height: 40px;
  background-color: #409eff;
  border: 1px solid #2d55a6;
  border-radius: 4px;
  color: #fff;
  cursor: pointer;
  font-size: 15px;
}
.btn-m:hover {
  background: #aadffd;
  border-color: #78c3f3;
  color: #fff;
}
.btn-m:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

/* 进度条样式 */
.progress-box {
  width: 400px;
  margin-top: 20px;
}
.progress-bar {
  width: 100%;
  height: 20px;
  background-color: #e0e0e0;
  border-radius: 10px;
  overflow: hidden;
}
.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #409eff, #67c23a);
  border-radius: 10px;
  transition: width 0.3s ease;
}
.progress-text {
  display: flex;
  justify-content: space-between;
  margin-top: 8px;
  font-size: 14px;
  color: #666;
}
.progress-detail {
  text-align: center;
  margin-top: 5px;
  font-size: 12px;
  color: #999;
}
</style>
