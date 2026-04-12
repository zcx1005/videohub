<template>
  <div class="upload-box">
    <div class="upload-inner">
      <form class="top-bard" @submit.prevent="uploadVideo">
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
            <input type="file" id="file" @change="upload" accept=".mp4,video/mp4" />
          </a>
        </div>
      </div>

      <button class="btn-m" :disabled="isUploading" @click="uploadVideo">
        {{ isUploading ? '上传中...' : '上传视频' }}
      </button>
    </div>

    <AlertMsg ref="AlertMsg"></AlertMsg>
  </div>
</template>

<script>
import { postRequest, uploadRequest } from '@/api'
import VHSelect from "../VH-Select/VH-Select.vue";
import AlertMsg from "../AlertMsg/AlertMsg.vue";

export default {
  name: 'VH-Upload',
  components: {AlertMsg, VHSelect},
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
      uploadVideoData: null,
      videoPreviewUrl: '',
      isUploading: false,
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

    upload(e) {
      const item = e.target.files && e.target.files[0]
      if (!item) return

      const ext = item.name.split('.').pop()?.toLowerCase()

      if (item.type !== 'video/mp4' && ext !== 'mp4') {
        this.$refs.AlertMsg.addMsg(2, '只能选择 mp4 视频文件')
        e.target.value = ''
        return
      }

      this.uploadVideoData = item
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
      this.uploadVideoData = null

      if (this.videoPreviewUrl) {
        URL.revokeObjectURL(this.videoPreviewUrl)
        this.videoPreviewUrl = ''
      }

      const fileInput = document.getElementById('file')
      if (fileInput) {
        fileInput.value = ''
      }
    },

    uploadVideo() {
      if (this.uploadForm.title.length < 1) {
        this.errForm.titlemsg = '请输入视频标题'
        this.errForm.title = true
        return
      }

      if (!this.uploadForm.cid || this.uploadForm.cid <= 0) {
        this.$refs.AlertMsg.addMsg(2, '请选择视频分类')
        return
      }

      if (!this.uploadVideoData) {
        this.$refs.AlertMsg.addMsg(2, '请选择要上传的视频文件')
        return
      }

      const formData = new FormData()
      formData.append('detail', this.uploadForm.title)
      formData.append('cid', String(this.uploadForm.cid))
      formData.append('file', this.uploadVideoData)

      this.isUploading = true

      uploadRequest('/video/upload', formData)
          .then((res) => {
            switch (res.code) {
              case 600:
                this.$refs.AlertMsg.addMsg(2, '文件参数错误')
                break
              case 601:
                this.$refs.AlertMsg.addMsg(2, '视频标题不能为空')
                break
              case 602:
                this.$refs.AlertMsg.addMsg(2, '视频分类参数错误')
                break
              case 201:
                this.$refs.AlertMsg.addMsg(2, '文件类型不符合要求，只支持 mp4')
                break
              case 202:
                this.$refs.AlertMsg.addMsg(2, '读取文件流失败')
                break
              case 203:
                this.$refs.AlertMsg.addMsg(2, '视频上传过程中出现异常')
                break
              case 204:
                this.$refs.AlertMsg.addMsg(2, '视频存储过程出现异常')
                break
              case 200:
                this.$refs.AlertMsg.addMsg(
                    1,
                    '上传成功，视频ID：' + (res.data?.vid ?? '')
                )
                this.resetForm()
                setTimeout(() => {
                  window.location.reload()
                }, 800)
                break
              default:
                this.$refs.AlertMsg.addMsg(2, '未知错误：' + res.msg)
            }
          })
          .catch((err) => {
            this.$refs.AlertMsg.addMsg(2, '上传异常：' + err)
          })
          .finally(() => {
            this.isUploading = false
          })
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
.upload-box {
  width: 100%;
  height: 100%;
  padding: 30px;
  box-sizing: border-box;
  background-color: #fff;
  border-radius: 8px;
}
.upload-inner {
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
#file {
  cursor: pointer;
}
.btn-m {
  margin-top: 30px;
  margin-left: 11px;
  width: 90px;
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
</style>