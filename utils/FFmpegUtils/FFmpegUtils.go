/*
 * @Descripttion: 转码库工具 - FFmpeg Utils
 * @Author: Awaffer
 * @Date: 2025/06/16 上午 11:47
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/07/20 下午 04:20
 */
package FFmpegUtils

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"videohub/utils/LogUtils"
	"videohub/utils/SystemUtils"
)

// 注意:此部分工具都必须要求系统环境内有FFmpeg的环境
// Note: this part of tools must have ffmpeg environment in the system environment

// 分辨率配置
type Resolution struct {
	Name    string // 名称，如 "1080p"
	Width   int    // 宽度
	Height  int    // 高度
	Bitrate string // 视频码率
	Audio   string // 音频码率
}

// 预设分辨率列表
var Resolutions = []Resolution{
	{Name: "1080p", Width: 1920, Height: 1080, Bitrate: "4000k", Audio: "192k"},
	{Name: "720p", Width: 1280, Height: 720, Bitrate: "2500k", Audio: "128k"},
	{Name: "480p", Width: 854, Height: 480, Bitrate: "1000k", Audio: "96k"},
	{Name: "360p", Width: 640, Height: 360, Bitrate: "500k", Audio: "64k"},
}

/**
 * @Descripttion: 截取视频封面 - Capture video cover
 * @Author: Awaffer
 * @Date: 2025/06/16 下午 03:39
 * @Param: filePath (string)
 * @Param: coverPath (string)
 * @Return: result (int)
 */
func GetVideoCover(filePath string, converPath string) int {
	// -y:覆盖已有文件，-ss 30:从视频第30s开始截取，-i filePath：输入视频，-f mjpeg：指定输出格式，-t 1：截取1s，-s 520x290：输出分辨率，converPath.png：输出文件名（生成一个 520x290 的封面图片）
	cmd := "ffmpeg -y -ss 30 -i " + filePath + " -f mjpeg -t 1 -s 520x290 " + converPath + ".png"
	osSys := SystemUtils.GetSystemInfo()
	if osSys == 1 {
		_, err := SystemUtils.RunLinuxCommand(cmd)
		if err != nil {
			return 0
		}
	} else if osSys == 2 {
		_, err := SystemUtils.RunWindowsCommand(cmd)
		if err != nil {
			return 0
		}
	} else {
		return 0
	}
	return 1
}

/**
 * @Descripttion: 二次编码视频 - Recode Video
 * @Author: Awaffer
 * @Date: 2025/06/16 下午 03:44
 * @Param: filePath (string)
 * @Param: outPath (string)
 * @Return: result (int)
 */
func RecodeVideo(filePath string, outPath string) int {
	// -movflags faststart：优化mp4让在线播放更快（前置moov box），-acodec copy：音频不重新编码，-vcodec copy：视频不重新编码。 输出一个更适合在线播放的视频文件。（移动 moov box 到文件前面，使浏览器播放器更快加载）。
	cmd := "ffmpeg -i " + filePath + " -movflags faststart -acodec copy -vcodec copy " + outPath
	osSys := SystemUtils.GetSystemInfo()
	if osSys == 1 {
		_, err := SystemUtils.RunLinuxCommand(cmd)
		if err != nil {
			return 0
		}
	} else if osSys == 2 {
		_, err := SystemUtils.RunWindowsCommand(cmd)
		if err != nil {
			return 0
		}
	} else {
		return 0
	}
	return 1
}

/**
 * @Descripttion: 获取视频分辨率 - Get Video Resolution
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 04:25
 * @Param: filePath (string)
 * @Return: width, height (int, int)
 */
func GetVideoResolution(filePath string) (int, int, error) {
	// 使用 ffprobe 获取视频分辨率
	cmd := fmt.Sprintf("ffprobe -v error -select_streams v:0 -show_entries stream=width,height -of csv=s=x:p=0 \"%s\"", filePath)
	
	var output string
	var err error
	osSys := SystemUtils.GetSystemInfo()
	if osSys == 1 {
		output, err = SystemUtils.RunLinuxCommand(cmd)
	} else if osSys == 2 {
		output, err = SystemUtils.RunWindowsCommand(cmd)
	} else {
		return 0, 0, fmt.Errorf("unsupported OS")
	}
	
	if err != nil {
		LogUtils.Logger("[FFmpeg] 获取视频分辨率失败: " + err.Error())
		return 0, 0, err
	}
	
	// 解析输出，格式为 "1920x1080"
	output = strings.TrimSpace(output)
	parts := strings.Split(output, "x")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid resolution format: %s", output)
	}
	
	width, _ := strconv.Atoi(parts[0])
	height, _ := strconv.Atoi(parts[1])
	return width, height, nil
}

/**
 * @Descripttion: 转码为指定分辨率 - Transcode to specified resolution
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 04:30
 * @Param: inputPath (string) - 输入视频路径
 * @Param: outputPath (string) - 输出视频路径
 * @Param: res (Resolution) - 目标分辨率配置
 * @Return: error
 */
func TranscodeToResolution(inputPath string, outputPath string, res Resolution) error {
	// 使用 H.264 编码，保持宽高比，添加 faststart 优化
	// -vf scale：缩放视频，-2 表示自动计算保持宽高比
	// -c:v libx264：使用 H.264 编码
	// -preset medium：编码速度/质量平衡
	// -crf 23：恒定质量因子
	// -c:a aac：音频使用 AAC 编码
	cmd := fmt.Sprintf(
		"ffmpeg -y -i \"%s\" -vf \"scale=%d:-2\" -c:v libx264 -preset medium -b:v %s -c:a aac -b:a %s -movflags +faststart \"%s\"",
		inputPath, res.Width, res.Bitrate, res.Audio, outputPath,
	)
	
	osSys := SystemUtils.GetSystemInfo()
	var err error
	if osSys == 1 {
		_, err = SystemUtils.RunLinuxCommand(cmd)
	} else if osSys == 2 {
		_, err = SystemUtils.RunWindowsCommand(cmd)
	} else {
		return fmt.Errorf("unsupported OS")
	}
	
	if err != nil {
		LogUtils.Logger(fmt.Sprintf("[FFmpeg] 转码到 %s 失败: %s", res.Name, err.Error()))
		return err
	}
	
	LogUtils.Logger(fmt.Sprintf("[FFmpeg] 转码到 %s 完成: %s", res.Name, outputPath))
	return nil
}

/**
 * @Descripttion: 生成 HLS 切片 - Generate HLS segments
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 04:35
 * @Param: inputPath (string) - 输入视频路径（已转码的特定分辨率）
 * @Param: outputDir (string) - 输出目录
 * @Param: resName (string) - 分辨率名称，如 "720p"
 * @Return: m3u8Path (string), error
 */
func GenerateHLS(inputPath string, outputDir string, resName string) (string, error) {
	// 创建输出目录
	resDir := filepath.Join(outputDir, resName)
	if err := os.MkdirAll(resDir, 0755); err != nil {
		return "", err
	}
	
	m3u8Path := filepath.Join(resDir, "index.m3u8")
	segmentPattern := filepath.Join(resDir, "segment_%03d.ts")
	
	// HLS 参数说明：
	// -hls_time 10：每个切片10秒
	// -hls_list_size 0：播放列表包含所有切片
	// -hls_segment_filename：切片文件名模式
	// -f hls：输出格式为 HLS
	cmd := fmt.Sprintf(
		"ffmpeg -y -i \"%s\" -c:v copy -c:a copy -hls_time 10 -hls_list_size 0 -hls_segment_filename \"%s\" -f hls \"%s\"",
		inputPath, segmentPattern, m3u8Path,
	)
	
	osSys := SystemUtils.GetSystemInfo()
	var err error
	if osSys == 1 {
		_, err = SystemUtils.RunLinuxCommand(cmd)
	} else if osSys == 2 {
		_, err = SystemUtils.RunWindowsCommand(cmd)
	} else {
		return "", fmt.Errorf("unsupported OS")
	}
	
	if err != nil {
		LogUtils.Logger(fmt.Sprintf("[FFmpeg] 生成 HLS %s 失败: %s", resName, err.Error()))
		return "", err
	}
	
	LogUtils.Logger(fmt.Sprintf("[FFmpeg] 生成 HLS %s 完成: %s", resName, m3u8Path))
	return m3u8Path, nil
}

/**
 * @Descripttion: 生成 HLS 主播放列表（多分辨率自适应）- Generate HLS master playlist
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 04:40
 * @Param: outputDir (string) - 输出目录
 * @Param: availableRes ([]Resolution) - 可用的分辨率列表
 * @Return: masterPath (string), error
 */
func GenerateMasterPlaylist(outputDir string, availableRes []Resolution) (string, error) {
	masterPath := filepath.Join(outputDir, "master.m3u8")
	
	var content strings.Builder
	content.WriteString("#EXTM3U\n")
	content.WriteString("#EXT-X-VERSION:3\n")
	
	for _, res := range availableRes {
		// 计算带宽（码率转换为 bps）
		bitrateStr := strings.TrimSuffix(res.Bitrate, "k")
		bitrate, _ := strconv.Atoi(bitrateStr)
		bandwidth := bitrate * 1000
		
		// 添加流信息
		content.WriteString(fmt.Sprintf(
			"#EXT-X-STREAM-INF:BANDWIDTH=%d,RESOLUTION=%dx%d,NAME=\"%s\"\n",
			bandwidth, res.Width, res.Height, res.Name,
		))
		content.WriteString(fmt.Sprintf("%s/index.m3u8\n", res.Name))
	}
	
	// 写入文件
	if err := os.WriteFile(masterPath, []byte(content.String()), 0644); err != nil {
		LogUtils.Logger("[FFmpeg] 生成主播放列表失败: " + err.Error())
		return "", err
	}
	
	LogUtils.Logger("[FFmpeg] 生成主播放列表完成: " + masterPath)
	return masterPath, nil
}

/**
 * @Descripttion: 完整的视频处理流程 - Full video processing pipeline
 *                1. 获取原始分辨率
 *                2. 根据原始分辨率确定要生成的分辨率列表
 *                3. 转码为各个分辨率
 *                4. 为每个分辨率生成 HLS 切片
 *                5. 生成主播放列表
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 04:45
 * @Param: inputPath (string) - 原始视频路径
 * @Param: outputDir (string) - 输出目录（如 /HLS/vid_123/）
 * @Return: availableRes ([]string), error
 */
func ProcessVideoFull(inputPath string, outputDir string) ([]string, error) {
	// 1. 获取原始分辨率
	srcWidth, srcHeight, err := GetVideoResolution(inputPath)
	if err != nil {
		return nil, fmt.Errorf("获取视频分辨率失败: %v", err)
	}
	
	LogUtils.Logger(fmt.Sprintf("[FFmpeg] 原始分辨率: %dx%d", srcWidth, srcHeight))
	
	// 2. 确定要生成的分辨率列表（只生成小于等于原始分辨率的）
	var targetRes []Resolution
	for _, res := range Resolutions {
		if res.Height <= srcHeight {
			targetRes = append(targetRes, res)
		}
	}
	
	// 如果原始分辨率太低，至少保留最低的 360p
	if len(targetRes) == 0 {
		targetRes = append(targetRes, Resolutions[len(Resolutions)-1])
	}
	
	// 创建输出目录
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("创建输出目录失败: %v", err)
	}
	
	var availableResNames []string
	
	// 3 & 4. 转码并生成 HLS
	for _, res := range targetRes {
		// 转码后的临时文件
		transcodedPath := filepath.Join(outputDir, fmt.Sprintf("%s.mp4", res.Name))
		
		// 转码
		if err := TranscodeToResolution(inputPath, transcodedPath, res); err != nil {
			LogUtils.Logger(fmt.Sprintf("[FFmpeg] 跳过 %s: %v", res.Name, err))
			continue
		}
		
		// 生成 HLS
		_, err := GenerateHLS(transcodedPath, outputDir, res.Name)
		if err != nil {
			LogUtils.Logger(fmt.Sprintf("[FFmpeg] HLS %s 失败: %v", res.Name, err))
			continue
		}
		
		// 删除临时转码文件（可选，保留以便调试）
		// os.Remove(transcodedPath)
		
		availableResNames = append(availableResNames, res.Name)
	}
	
	if len(availableResNames) == 0 {
		return nil, fmt.Errorf("没有成功生成任何分辨率")
	}
	
	// 5. 生成主播放列表
	var finalRes []Resolution
	for _, name := range availableResNames {
		for _, res := range Resolutions {
			if res.Name == name {
				finalRes = append(finalRes, res)
				break
			}
		}
	}
	
	_, err = GenerateMasterPlaylist(outputDir, finalRes)
	if err != nil {
		return nil, fmt.Errorf("生成主播放列表失败: %v", err)
	}
	
	return availableResNames, nil
}
