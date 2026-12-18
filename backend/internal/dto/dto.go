package dto

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UserOut struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
	TenantID int    `json:"tenant_id"`
}

type LoginResponse struct {
	Token string  `json:"token"`
	User  UserOut `json:"user"`
}

type CreateTenantRequest struct {
	Name         string `json:"name" binding:"required"`
	Slug         string `json:"slug" binding:"required"`
	ContactEmail string `json:"contact_email" binding:"required,email"`
	AdminEmail   string `json:"admin_email" binding:"required,email"`
	AdminName    string `json:"admin_name" binding:"required"`
	AdminPassword string `json:"admin_password" binding:"required,min=8"`
}

type UpdateTenantStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=active inactive"`
}

type CreateUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	FullName string `json:"full_name" binding:"required"`
	Role     string `json:"role" binding:"required,oneof=org_admin project_manager team_member"`
}

type UpdateUserRequest struct {
	FullName *string `json:"full_name"`
	Role     *string `json:"role"`
	IsActive *bool   `json:"is_active"`
}

type UpdateOrgRequest struct {
	Name         *string `json:"name"`
	ContactEmail *string `json:"contact_email"`
}

type CreateProjectRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	ManagerID   *int    `json:"manager_id"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

type UpdateProjectRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
	Priority    *string `json:"priority"`
	ManagerID   *int    `json:"manager_id"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

type AddMembersRequest struct {
	UserIDs []int `json:"user_ids" binding:"required"`
}

type CreateTaskRequest struct {
	ProjectID   int     `json:"project_id" binding:"required"`
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date"`
	AssigneeID  *int    `json:"assignee_id"`
}

type UpdateTaskRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
	Priority    *string `json:"priority"`
	DueDate     *string `json:"due_date"`
	AssigneeID  *int    `json:"assignee_id"`
}

type CreateCommentRequest struct {
	Body string `json:"body" binding:"required"`
}
