/*
 * @Descripttion: 图片模型 - Photo Model
 * @Author: Awaffer
 * @Date: 2025/07/08 下午 10:48
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/07/08 下午 10:48
 */
package PhotoModel

import "time"

/**
 * @Descripttion: 图片基本模型 - Photo base model
 * @Author: Awaffer
 * @Date: 2025/07/08 下午 11:03
 */
type PhotoModel struct {
	Pid        int    `gorm:"primary_key" json:"pid"`
	Plast      string `json:"plast"`
	Isdelete   int    `json:"isdelete"`
	Createtime time.Time
	Updatetime time.Time
}

/**
 * @Descripttion: 图片数据返回模型 - Photo data return model
 * @Author: Awaffer
 * @Date: 2025/07/08 下午 11:03
 */
type PhotoModelRe struct {
	Pid        int       `json:"pid"`
	Plast      string    `json:"plast"`
	Isdelete   int       `json:"isdelete"`
	Createtime time.Time `json:"createtime"`
}

/**
 * @Descripttion: 图片搜索模型 - Photo search model
 * @Author: Awaffer
 * @Date: 2025/07/08 下午 11:03
 */
type PhotoSearch struct {
	Page int `json:"page"`
	Size int `json:"size"`
}
