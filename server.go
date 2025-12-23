package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Server struct {
	Echo        *echo.Echo
	FileService *FileService
}

func NewServer(fs *FileService) *Server {
	e := echo.New()
	s := &Server{
		Echo:        e,
		FileService: fs,
	}

	s.setupHandlers()

	return s
}

func GetCurrentUserId(c echo.Context) string {
	userId := c.Get("userId").(string)

	return userId
}

func (s *Server) setupHandlers() {
	fileGroup := s.Echo.Group("/file")
	fileGroup.POST("", s.uploadFile)
	fileGroup.GET("", s.downloadFile)
	fileGroup.POST("/share", s.shareFile)
	fileGroup.POST("/revoke", s.revokeAccess)
}

type ErrorResp struct {
	Error string `json:"error"`
}

func (s *Server) uploadFile(c echo.Context) error {
	return s.FileService.UploadFile(c)
}

func (s *Server) downloadFile(c echo.Context) error {
	return s.FileService.DownloadFile(c, c.Param("fileId"))
}

type ShareFileRequest struct {
	FileId string       `json:"file_id"`
	UserId string       `json:"user_id"`
	Perm   []Permission `json:"perm"`
}

func (s *Server) shareFile(c echo.Context) error {
	userId := GetCurrentUserId(c)

	var req ShareFileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResp{Error: "could not decode request body from json"})
	}

	if req.UserId == userId {
		return c.JSON(http.StatusForbidden, ErrorResp{Error: "users are not allowed to share with themselves"})
	}

	return s.FileService.AddFilePermissions(c, req.UserId, req.FileId, req.Perm...)
}

type RevokeAccessRequest struct {
	UserId string       `json:"user_id"`
	FileId string       `json:"file_id"`
	Perm   []Permission `json:"perm"`
}

func (s *Server) revokeAccess(c echo.Context) error {
	var req RevokeAccessRequest
	err := c.Bind(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResp{Error: "could not decode request body from json"})
	}

	return s.FileService.RevokeAccess(c, req.UserId, req.FileId, req.Perm...)
}
