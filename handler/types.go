package handler

type ProjectRequest struct {
    Name        string `json:"name"`
    Description string `json:"description"`
    Deadline    string `json:"deadline"`
    UserID      uint   `json:"user_id"`
}
type ProjectResponse struct {
    ID          uint             `json:"id"`
    Name        string           `json:"name"`
    Description string           `json:"description"`
    Deadline    string           `json:"deadline"`
    User        *UserResponse    `json:"user,omitempty"`
    Commits     []CommitResponse `json:"commits,omitempty"`
}

type CommitResponse struct {
    ID        uint   `json:"id"`
    Message   string `json:"message"`
    Rating    int    `json:"rating"`
    Date      string `json:"date"`
}

type UserResponse struct {
    ID       uint   `json:"id"`
    Username string `json:"username"`
    Email    string `json:"email"`
}
