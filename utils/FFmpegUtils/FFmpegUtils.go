/*
 * @Descripttion: 转码库工具 - FFmpeg Utils
 * @Author: Awaffer
 * @Date: 2025/06/16 上午 11:47
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/06/16 上午 11:47
 */
package FFmpegUtils

import "videohub/utils/SystemUtils"

// 注意:此部分工具都必须要求系统环境内有FFmpeg的环境
// Note: this part of tools must have ffmpeg environment in the system environment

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
