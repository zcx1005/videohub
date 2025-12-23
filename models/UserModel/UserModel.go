/*
 * @Descripttion: 用户模型 - User Model
 * @Author: Awaffer
 * @Date: 2025-9-21 13:49
 * @LastEditors: Awaffer
 * @LastEditTime: 2025-11-21 13:49
 */

package UserModel

import "time"

/**
 * @Descripttion: 用户模型 - User Model
 * @Author: Awaffer
 * @Date: 2025-9-21 13:49
 */
type User struct {
	Uid         int    `gorm:"primaryKey" json:"uid"`
	Account     string `json:"account"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	Salt        string
	Avatar      string
	Isadmin     int
	Isuploader  int
	Isdelete    int
	Create_Time time.Time
	Update_Time time.Time
}

/**
 * @Descripttion: 用户注册模型 - User Register Model
 * @Author: Awaffer
 * @Date: 2025-9-21 13:49
 */
type UserRegister struct {
	Uid         int    `gorm:"primaryKey" json:"uid"`
	Account     string `json:"account"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	Salt        string
	Isadmin     int
	Isuploader  int
	Isdelete    int
	Avatar      string
	Create_Time time.Time
}

/**
 * @Descripttion: 用户更新密码模型 - User UpdatePassword Model
 * @Author: Awaffer
 * @Date: 2025-9-21 13:49
 */
type UserUpdatePassword struct {
	Account     string `json:"account"`
	Password    string `json:"password"`
	RePassword  string `json:"rePassword"`
	NewPassword string `json:"newPassword"`
}

/**
 * @Descripttion: 用户编辑模型 - User Edit Model
 * @Author: Awaffer
 * @Date: 2025-9-21 13:49
 */
type EditUser struct {
	Uid        int    `gorm:"primaryKey" json:"uid"`
	Account    string `json:"account"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	Salt       string
	Avatar     string `json:"avatar"`
	Isadmin    int    `json:"isadmin"`
	Isuploader int    `json:"isuploader"`
	Isdelete   int    `json:"isdelete"`
}

/**
 * @Descripttion: 后台用户搜索模型 - Admin Search User Model
 * @Author: Awaffer
 * @Date: 2025-9-21 13:49
 */
type UserAdminSearch struct {
	Uid      int    `json:"uid"`
	Account  string `json:"account"`
	Username string `json:"username"`
	Page     int    `json:"page"`
	Size     int    `json:"size"`
}

/**
 * @Descripttion: 后台用户模型 - Admin User Model
 * @Author: Awaffer
 * @Date: 2025-9-21 13:49
 */
type UserAdminRe struct {
	Uid         int       `json:"uid"`
	Account     string    `json:"account"`
	Username    string    `json:"username"`
	Avatar      string    `json:"avatar"`
	Isadmin     int       `json:"isadmin"`
	Isuploader  int       `json:"isuploader"`
	Isdelete    int       `json:"isdelete"`
	Create_Time time.Time `json:"create_time"`
}
