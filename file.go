package main

import (
	"log"
	"net/http"
	"slices"
	"sync"

	"github.com/labstack/echo/v4"
)

type FileService struct {
	files map[string]*FileMetadata
	mu    sync.RWMutex
}

type FileMetadata struct {
	OwnerId   string
	ShareData map[string][]Permission // userId -> []permission
	Path      string
}

// HasAccess checks if userId has perms on fileId
func (s *FileService) HasAccess(userID, fileId string, perms ...Permission) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	meta, exists := s.files[fileId]
	if !exists {
		return false
	}

	return meta.OwnerId == userID || Subslice(perms, meta.ShareData[userID])
}

func (s *FileService) RevokeAccess(c echo.Context, userID, fileId string, perms ...Permission) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	meta, exists := s.files[fileId]
	if !exists {
		return c.JSON(http.StatusBadRequest, ErrorResp{Error: "File not found"})
	}

	// only owner should be allowed to revoke permissions
	if GetCurrentUserId(c) != meta.OwnerId {
		return c.JSON(http.StatusForbidden, ErrorResp{Error: "Only owner is allowed to revoke permissions"})
	}

	activePerms := meta.ShareData[userID]
	for _, perm := range perms {
		if idx := slices.Index(activePerms, perm); idx > -1 {
			slices.Delete(meta.ShareData[userID], idx, idx+1)
		}
	}

	return c.JSON(http.StatusOK, "")
}

// AddFilePermissions adds perms to fileId for userId if requesting user is allowed to share them
func (s *FileService) AddFilePermissions(c echo.Context, userId, fileId string, perms ...Permission) error {
	requiredPerms, err := ShareableToRequiredPerms(perms)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResp{Error: err.Error()})
	}

	if !s.HasAccess(GetCurrentUserId(c), fileId, requiredPerms...) {
		return c.JSON(http.StatusForbidden, ErrorResp{Error: "You are not allowed to share these permissions"})
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	fileMetadata, ok := s.files[fileId]
	if !ok {
		return c.JSON(http.StatusBadRequest, ErrorResp{Error: "File not found"})
	}

	fileMetadata.ShareData[userId] = append(fileMetadata.ShareData[userId], perms...)

	return c.JSON(http.StatusOK, "")
}

func (s *FileService) DownloadFile(c echo.Context, fileId string) error {
	userId := GetCurrentUserId(c)

	if !s.HasAccess(userId, fileId, Read) {
		log.Printf("access to download file %s denied for user %s", fileId, userId)
		return c.JSON(http.StatusForbidden, ErrorResp{Error: "You are not allowed to download this file"})
	}

	s.mu.RLock()
	path := s.files[fileId].Path
	s.mu.RUnlock()

	return c.File(path)
}

func (s *FileService) UploadFile(c echo.Context) error {
	return c.JSON(http.StatusNotImplemented, ErrorResp{Error: "Not implemented"})
}
