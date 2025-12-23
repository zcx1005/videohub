/*
 * @Descripttion: 用户关系模型 - Relation Model
 * @Author: Awaffer
 * @Date: 2025/05/27 下午 03:47
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/05/27 下午 03:47
 */
package RelationModel

/**
 * @Descripttion: 用户关系模型 - Relation Model
 * @Author: Awaffer
 * @Date: 2025/05/27 下午 03:48
 */
type Relation struct {
	Id       int `gorm:"primaryKey" json:"id"`
	Uid      int `json:"uid"`
	Vid      int `json:"vid"`
	Isdelete int
}

/**
 * @Descripttion: Relation普通类型请求体 - Relation common type request struct
 * @Author: Awaffer
 * @Date: 2025/06/09 下午 03:25
 */
type RelationRequest struct {
	Page int `json:"page"`
	Size int `json:"size"`
}

/**
 * @Descripttion: Relation普通类型分类请求体 - Relation common type request Class struct
 * @Author: Awaffer
 * @Date: 2025/06/10 上午 10:30
 */
type RelationRequestClass struct {
	Cid  int `json:"cid"`
	Page int `json:"page"`
	Size int `json:"size"`
}

/**
 * @Descripttion: Relation普通类型搜索请求体 - Relation common type request Saerch struct
 * @Author: Awaffer
 * @Date: 2025/06/10 上午 10:38
 */
type RelationRequestSearch struct {
	Cid  int    `json:"cid"`
	Key  string `json:"key"`
	Page int    `json:"page"`
	Size int    `json:"size"`
}

/**
 * @Descripttion: Relation添加删除请求体 - Relation Add Delete Request Struct
 * @Author: Awaffer
 * @Date: 2025/06/10 下午 03:34
 */
type RelationRequestBody struct {
	Uid int `json:"uid"`
	Vid int `json:"vid"`
}
