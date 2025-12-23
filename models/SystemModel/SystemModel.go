/*
 * @Descripttion: 系统模型 - System Model
 * @Author: Awaffer
 * @Date: 2025/06/17 下午 06:19
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/06/17 下午 06:19
 */
package SystemModel

/**
 * @Descripttion: 磁盘信息模型 - Disk MOdel
 * @Author: Awaffer
 * @Date: 2025/06/17 下午 06:20
 */
type UsageStat struct {
	Path              string  `json:"path"`              // 磁盘路径
	Fstype            string  `json:"fstype"`            // 磁盘类型
	Total             uint64  `json:"total"`             // 磁盘总容量
	Free              uint64  `json:"free"`              // 磁盘剩余空间
	Used              uint64  `json:"used"`              // 磁盘已使用空间
	UsedPercent       float64 `json:"usedPercent"`       // 磁盘使用百分比
	InodesTotal       uint64  `json:"inodesTotal"`       // 磁盘inode总容量（linux中每个文件对应一个inode记录文件的元信息）
	InodesUsed        uint64  `json:"inodesUsed"`        // 已使用的inode数量
	InodesFree        uint64  `json:"inodesFree"`        // 可用inode数量
	InodesUsedPercent float64 `json:"inodesUsedPercent"` // inode使用百分比
}
