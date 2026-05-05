package main

import (
	"log"
	"net/http"
	"ops-ticket-backend/database"
	"ops-ticket-backend/models"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware 是全局鉴权中间件。
// 作用: 从 HTTP Headers 提取伪鉴权字段 "X-Role" 和 "X-User"，并将其注入到 Gin 的请求上下文中 (Context)，供后续路由使用。
// 返回: 若 Headers 缺失直接中断请求并返回 401 未授权。
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetHeader("X-Role")
		user := c.GetHeader("X-User")
		if role == "" || user == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "Missing X-Role or X-User header"})
			c.Abort()
			return
		}
		c.Set("role", role)
		c.Set("user", user)
		c.Next()
	}
}

// SuccessResponse 封装标准成功格式
func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": data})
}

// ErrorResponse 封装标准错误格式
func ErrorResponse(c *gin.Context, httpCode int, msg string) {
	c.JSON(httpCode, gin.H{"code": -1, "msg": msg})
}

// CreateTicket 处理工单创建请求。
// 提取参数: 通过 c.ShouldBindJSON 提取 Title, Description, Severity 等。从 Context 提取当前用户 "user"。
// 核心逻辑: 强制将 Status 设置为 0 (待处理)。并将当前用户设为 Creator。
// 返回: 返回新创建的 Ticket 数据，失败则返回 500。
func CreateTicket(c *gin.Context) {
	var ticket models.Ticket
	if err := c.ShouldBindJSON(&ticket); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "Invalid request parameters")
		return
	}

	ticket.Creator = c.GetString("user")
	ticket.Status = 0 // Enforce default Pending

	if err := database.DB.Create(&ticket).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "Failed to create ticket")
		return
	}
	SuccessResponse(c, ticket)
}

// GetTickets 根据角色返回工单列表。
// 提取参数: 从 Context 中提取当前 "role" 和 "user"。
// 核心逻辑: 如果角色为 "Employee"（员工），则在 GORM 查询中附加 creator 条件，仅返回其自己创建的工单；否则 ("Admin") 返回所有工单。
// 返回: 返回 Ticket 对象数组，默认按创建时间倒序排列。
func GetTickets(c *gin.Context) {
	role := c.GetString("role")
	user := c.GetString("user")

	db := database.DB
	if role == "Employee" {
		db = db.Where("creator = ?", user)
	}

	var tickets []models.Ticket
	if err := db.Order("created_at desc").Find(&tickets).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch tickets")
		return
	}
	SuccessResponse(c, tickets)
}

// UpdateStatus 处理工单的状态流转请求 (0->1->2 严格单向流转)。
// 提取参数: url param 中的工单 id，JSON body 中的 "status"，以及 Context 中的 "role" 和 "user"。
// 鉴权限制: 只有 role = "Admin" 可以调用，否则返回 403 Forbidden。
// 核心状态机校验:
// - 如果当前为 0，只允许流转到 1。并且会在流转成功的同时将 "Handler" 设置为当前的 "user"。
// - 如果当前为 1，只允许流转到 2。
// - 否则拦截并返回 400 Bad Request。更新成功后在控制台打印 [INFO] 操作归档日志。
// - 失败或违规将打印 [WARN] 级日志并响应错误。
func UpdateStatus(c *gin.Context) {
	role := c.GetString("role")
	user := c.GetString("user")

	if role != "Admin" {
		ErrorResponse(c, http.StatusForbidden, "Only Admin can update status")
		return
	}

	id := c.Param("id")
	var req struct {
		Status *int `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	var ticket models.Ticket
	if err := database.DB.First(&ticket, id).Error; err != nil {
		ErrorResponse(c, http.StatusNotFound, "Ticket not found")
		return
	}

	oldStatus := ticket.Status
	newStatus := *req.Status

	// [状态机校验]
	// 校验单向流转法则: 0 (待处理) -> 1 (处理中) -> 2 (已完成)
	// 第1步: 限制未接单工单只能置为处理中
	if oldStatus == 0 && newStatus != 1 {
		log.Printf("[WARN] Invalid status transition from 0 to %d for Ticket #%d by %s\n", newStatus, ticket.ID, user)
		ErrorResponse(c, http.StatusBadRequest, "Invalid status transition. 0 (Pending) can only go to 1 (Processing).")
		return
		// 第2步: 限制处理中工单只能置为完成结单
	} else if oldStatus == 1 && newStatus != 2 {
		log.Printf("[WARN] Invalid status transition from 1 to %d for Ticket #%d by %s\n", newStatus, ticket.ID, user)
		ErrorResponse(c, http.StatusBadRequest, "Invalid status transition. 1 (Processing) can only go to 2 (Completed).")
		return
		// 第3步: 如果已经处于终态(2)，直接拦截任何流转尝试
	} else if oldStatus == 2 {
		log.Printf("[WARN] Invalid status transition from 2 to %d for Ticket #%d by %s\n", newStatus, ticket.ID, user)
		ErrorResponse(c, http.StatusBadRequest, "Ticket is already completed and cannot be changed.")
		return
	}

	updates := models.Ticket{Status: newStatus}
	// 当管理员首次接单时 (0 -> 1)，自动将其记录为该工单的责任人 (Handler)
	if oldStatus == 0 && newStatus == 1 {
		updates.Handler = user
	}

	if err := database.DB.Model(&ticket).Updates(&updates).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "Failed to update ticket status")
		return
	}

	log.Printf("[INFO] Ticket #%d status changed from %d to %d by %s\n", ticket.ID, oldStatus, newStatus, user)
	SuccessResponse(c, updates)
}

// GetDashboard 返回针对当前角色的业务基础统计大盘数据。
// 提取参数: Context 中存储的 "role" 和 "user"。
// 核心逻辑: Admin 统览全局；Employee 只查询自身创建的数据。通过 GORM 分组 Group("status")，高效统计出各个状态的工单数量。
// 返回: JSON 数据包含 pending, processing, completed 和 total 字段。
func GetDashboard(c *gin.Context) {
	role := c.GetString("role")
	user := c.GetString("user")

	db := database.DB.Model(&models.Ticket{})
	if role == "Employee" {
		db = db.Where("creator = ?", user)
	}

	var results []struct {
		Status int
		Count  int
	}
	if err := db.Select("status, count(*) as count").Group("status").Scan(&results).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch dashboard stats")
		return
	}

	stats := map[string]int{"pending": 0, "processing": 0, "completed": 0, "total": 0}
	for _, res := range results {
		switch res.Status {
		case 0:
			stats["pending"] = res.Count
		case 1:
			stats["processing"] = res.Count
		case 2:
			stats["completed"] = res.Count
		}
		stats["total"] += res.Count
	}
	SuccessResponse(c, stats)
}

// DeleteTicket 允许管理员删除工单
// 提取参数: url param 中的工单 id，Context 中的 "role"。
// 鉴权限制: 只有 role = "Admin" 可以调用，否则返回 403 Forbidden。
func DeleteTicket(c *gin.Context) {
	role := c.GetString("role")
	user := c.GetString("user")

	if role != "Admin" {
		ErrorResponse(c, http.StatusForbidden, "Only Admin can delete tickets")
		return
	}

	id := c.Param("id")
	if err := database.DB.Delete(&models.Ticket{}, id).Error; err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "Failed to delete ticket")
		return
	}

	log.Printf("[INFO] Ticket #%s deleted by %s\n", id, user)
	SuccessResponse(c, nil)
}

func main() {
	database.InitDB()

	r := gin.Default()
	r.Use(AuthMiddleware())

	api := r.Group("/api/tickets")
	{
		api.POST("", CreateTicket)
		api.GET("", GetTickets)
		api.PUT("/:id/status", UpdateStatus)
		api.GET("/dashboard", GetDashboard)
		api.DELETE("/:id", DeleteTicket)
	}

	log.Println("[INFO] Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
