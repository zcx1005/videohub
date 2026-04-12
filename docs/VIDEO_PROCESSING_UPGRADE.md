# VideoHub 视频处理系统升级说明

## 一、新增功能概览

本次升级实现了以下核心功能，模拟真实视频网站的视频处理流程：

1. **播放量防刷机制** - 同一用户同一视频 5 分钟内只计一次播放量
2. **分片上传** - 支持大文件断点续传
3. **异步视频处理** - 使用 goroutine + channel 实现后台处理队列
4. **多分辨率转码** - 自动转码为 1080p/720p/480p/360p
5. **HLS 流式播放** - 生成 m3u8 + ts 切片，支持自适应码率

---

## 二、系统架构

### 完整的视频上传到播放流程

```
用户上传                                    服务端处理
───────────────────────────────────────────────────────────────────────────
1. 前端分片上传
   ├─ POST /chunk/init          →  创建上传任务，预分配 vid
   │                                返回 uploadId
   │
   ├─ POST /chunk/upload (循环)  →  保存每个分片到临时目录
   │   (5MB/片)                     更新已上传分片记录
   │
   └─ POST /chunk/merge         →  合并所有分片为完整 mp4
                                    提交到异步处理队列
                                        ↓
2. 异步处理 Worker (goroutine)
   ├─ 更新状态为"处理中"
   ├─ 截取视频封面
   ├─ 获取原始分辨率
   ├─ 多分辨率转码 (FFmpeg)
   │   ├─ 1080p (如果原始 >= 1080p)
   │   ├─ 720p
   │   ├─ 480p
   │   └─ 360p
   ├─ 生成 HLS 切片 (每个分辨率)
   │   ├─ index.m3u8
   │   └─ segment_xxx.ts
   ├─ 生成主播放列表 master.m3u8
   └─ 更新状态为"完成"
                                        ↓
3. 用户播放
   ├─ GET /chunk/status?vid=xxx  →  检查处理状态
   │   (轮询直到完成)
   │
   ├─ GET /chunk/hls?vid=xxx     →  获取 HLS 播放信息
   │
   └─ 前端 hls.js 加载 master.m3u8
       自动选择最佳清晰度播放
```

---

## 三、新增文件清单

### 后端 (Go)

| 文件路径 | 说明 |
|---------|------|
| `caches/WatchCache/WatchCache.go` | 播放量防刷 Redis 缓存 |
| `models/ChunkModel/ChunkModel.go` | 分片上传数据模型 |
| `services/ChunkServices/ChunkServices.go` | 分片上传服务层 |
| `services/VideoWorker/VideoWorker.go` | 异步视频处理 Worker |
| `controllers/ChunkController/ChunkController.go` | 分片上传控制器 |

### 前端 (Vue)

| 文件路径 | 说明 |
|---------|------|
| `frontend/src/components/VH-ChunkUpload/VH-ChunkUpload.vue` | 分片上传组件 |

### 修改的文件

| 文件路径 | 修改内容 |
|---------|---------|
| `configs/config.yaml` | 新增 chunkFile、hlsFile 路径配置 |
| `SQL/videohub.sql` | 新增 status、resolution 字段，chunk_uploads 表 |
| `models/VideoModel/VideoModel.go` | 新增状态常量和 HLS 相关模型 |
| `services/VideoServices/VideoServices.go` | 新增状态更新方法，查询只返回已完成视频 |
| `controllers/WatchController/WatchController.go` | 集成防刷机制 |
| `utils/FFmpegUtils/FFmpegUtils.go` | 新增多分辨率转码和 HLS 生成 |
| `router/Router.go` | 新增分片上传路由组，初始化 Worker |
| `frontend/src/views/video/video.vue` | 集成 HLS 播放器 |
| `frontend/src/api/http.js` | 新增 uploadChunk 方法 |

---

## 四、数据库变更

### 1. videodata 表新增字段

```sql
ALTER TABLE `videodata` ADD COLUMN `status` int(1) NULL DEFAULT 0 
    COMMENT '视频处理状态: 0=上传中, 1=处理中, 2=完成, 3=失败' AFTER `isdelete`;
    
ALTER TABLE `videodata` ADD COLUMN `resolution` varchar(20) NULL DEFAULT NULL 
    COMMENT '原始分辨率' AFTER `status`;
    
ALTER TABLE `videodata` ADD INDEX `status`(`status`) USING BTREE;
```

### 2. 新增 chunk_uploads 表

```sql
CREATE TABLE `chunk_uploads` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `upload_id` varchar(64) NOT NULL COMMENT '上传任务ID',
    `vid` int(11) NOT NULL COMMENT '关联的视频ID',
    `uid` int(11) NOT NULL COMMENT '上传用户ID',
    `filename` varchar(255) NOT NULL COMMENT '原始文件名',
    `file_size` bigint(20) NOT NULL COMMENT '文件总大小',
    `chunk_size` bigint(20) NOT NULL COMMENT '分片大小',
    `chunk_count` int(11) NOT NULL COMMENT '分片总数',
    `uploaded_chunks` varchar(2000) DEFAULT '' COMMENT '已上传的分片索引',
    `status` int(1) NOT NULL DEFAULT 0 COMMENT '状态',
    `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE INDEX `upload_id`(`upload_id`),
    INDEX `vid`(`vid`),
    INDEX `uid`(`uid`)
) ENGINE = InnoDB;
```

---

## 五、配置文件变更

在 `configs/config.yaml` 中新增：

```yaml
files:
  video:
    chunkFile: "F:/videohub_data/Chunks/"   # 分片上传临时目录
    hlsFile: "F:/videohub_data/HLS/"        # HLS切片存储目录
```

**请确保这些目录存在且有写入权限。**

---

## 六、前端依赖

需要安装 hls.js 用于 HLS 播放：

```bash
cd frontend
npm install hls.js
# 或
yarn add hls.js
```

---

## 七、API 接口说明

### 分片上传接口

#### 1. 初始化上传
```
POST /chunk/init
Authorization: Bearer <token>

Request:
{
    "filename": "video.mp4",
    "fileSize": 104857600,    // 文件大小（字节）
    "chunkSize": 5242880,     // 分片大小（5MB）
    "chunkCount": 20,         // 分片总数
    "detail": "视频标题",
    "cid": 1                  // 分类ID
}

Response:
{
    "code": 200,
    "data": {
        "uploadId": "uuid-xxx",
        "vid": 1001
    }
}
```

#### 2. 上传分片
```
POST /chunk/upload
Content-Type: multipart/form-data
Authorization: Bearer <token>

Form Data:
- uploadId: "uuid-xxx"
- chunkIndex: 0
- file: <binary>

Response:
{
    "code": 200
}
```

#### 3. 获取上传进度
```
POST /chunk/progress
Authorization: Bearer <token>

Request:
{
    "uploadId": "uuid-xxx"
}

Response:
{
    "code": 200,
    "data": {
        "uploadId": "uuid-xxx",
        "chunkCount": 20,
        "uploadedCount": 15,
        "uploadedChunks": [0,1,2,...,14],
        "status": 0
    }
}
```

#### 4. 合并分片
```
POST /chunk/merge
Authorization: Bearer <token>

Request:
{
    "uploadId": "uuid-xxx"
}

Response:
{
    "code": 200,
    "data": {
        "vid": 1001,
        "status": 1  // 处理中
    }
}
```

#### 5. 获取视频处理状态
```
GET /chunk/status?vid=1001
Authorization: Bearer <token>

Response:
{
    "code": 200,
    "data": {
        "vid": 1001,
        "status": 2,  // 0=上传中, 1=处理中, 2=完成, 3=失败
        "hlsInfo": {...}  // status=2 时返回
    }
}
```

#### 6. 获取 HLS 播放信息
```
GET /chunk/hls?vid=1001
Authorization: Bearer <token>

Response:
{
    "code": 200,
    "data": {
        "vid": 1001,
        "status": 2,
        "masterUrl": "/file/hls/1001/master.m3u8",
        "qualities": ["1080p", "720p", "480p", "360p"],
        "coverUrl": "/file/cover/1001.png"
    }
}
```

---

## 八、HLS 文件结构

处理完成后，每个视频的 HLS 文件结构如下：

```
/HLS/
└── {vid}/
    ├── master.m3u8          # 主播放列表（多分辨率索引）
    ├── 1080p/
    │   ├── index.m3u8       # 1080p 播放列表
    │   ├── segment_000.ts
    │   ├── segment_001.ts
    │   └── ...
    ├── 720p/
    │   ├── index.m3u8
    │   └── segment_xxx.ts
    ├── 480p/
    │   └── ...
    └── 360p/
        └── ...
```

master.m3u8 示例：
```
#EXTM3U
#EXT-X-VERSION:3
#EXT-X-STREAM-INF:BANDWIDTH=4000000,RESOLUTION=1920x1080,NAME="1080p"
1080p/index.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=2500000,RESOLUTION=1280x720,NAME="720p"
720p/index.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=1000000,RESOLUTION=854x480,NAME="480p"
480p/index.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=500000,RESOLUTION=640x360,NAME="360p"
360p/index.m3u8
```

---

## 九、使用说明

### 1. 创建必要的目录

```bash
mkdir -p F:/videohub_data/Chunks
mkdir -p F:/videohub_data/HLS
```

### 2. 更新数据库

执行 `SQL/videohub.sql` 中的 ALTER 语句，或重新导入整个 SQL 文件。

### 3. 安装前端依赖

```bash
cd frontend
npm install hls.js
```

### 4. 确保 FFmpeg 已安装

系统需要安装 FFmpeg 并添加到 PATH 环境变量。

验证安装：
```bash
ffmpeg -version
ffprobe -version
```

### 5. 启动服务

```bash
go run main.go
```

---

## 十、注意事项

1. **FFmpeg 依赖**：多分辨率转码和 HLS 切片生成依赖 FFmpeg，请确保已正确安装。

2. **磁盘空间**：视频转码会生成多个分辨率版本，需要足够的磁盘空间（约为原始视频的 3-4 倍）。

3. **处理时间**：视频转码是 CPU 密集型操作，处理时间取决于视频时长和服务器性能。

4. **Worker 数量**：默认启动 2 个 Worker 并发处理，可在 `VideoWorker.go` 中调整 `workerCount`。

5. **兼容性**：
   - 新上传的视频会走新流程（分片上传 + HLS）
   - 旧视频仍然可以通过原有的 mp4 直接播放
   - 前端播放器会自动检测并回退到 mp4 播放

6. **防刷机制**：同一用户对同一视频，5 分钟内多次播放只计 1 次播放量，可在 `WatchCache.go` 中调整时间。

---

## 十一、面试要点

基于这次升级，面试时可以重点讲解：

1. **分片上传的实现原理**
   - 前端 File.slice() 切分文件
   - 后端保存分片 + 记录进度
   - 支持断点续传（通过 progress 接口获取已上传分片）

2. **异步处理架构**
   - goroutine + channel 实现生产者-消费者模式
   - Worker Pool 控制并发数
   - 状态机管理视频处理流程

3. **HLS 自适应码率原理**
   - master.m3u8 索引多个分辨率
   - 播放器根据网速自动切换
   - 分片下载，边下边播

4. **防刷机制设计**
   - Redis SetNX 原子操作
   - 用户+视频维度的限流 key
   - 对用户无感知（静默处理）
