package main

import (
	"encoding/json"
	"fmt"
)

type Permission int

const (
	Read = iota
	Write
	ShareRead
	ShareWrite
	ShareShareRead
	ShareShareWrite
)

var permissionNames = map[string]Permission{
	"read":              Read,
	"write":             Write,
	"share_read":        ShareRead,
	"share_write":       ShareWrite,
	"share_share_read":  ShareShareRead,
	"share_share_write": ShareShareWrite,
}

var SharePermissionsMap = map[Permission]Permission{
	Read:       ShareRead,
	Write:      ShareWrite,
	ShareRead:  ShareShareRead,
	ShareWrite: ShareShareWrite,
}

func ShareableToRequiredPerms(perms []Permission) ([]Permission, error) {
	result := make([]Permission, 0, len(perms))

	for _, perm := range perms {
		val, ok := SharePermissionsMap[perm]
		if !ok {
			return nil, fmt.Errorf("permission can't be shared")
		}
		result = append(result, val)
	}

	return result, nil
}

func (p *Permission) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	val, ok := permissionNames[str]
	if !ok {
		return fmt.Errorf("permission '%s' is not a valid permission type", str)
	}

	*p = val
	return nil
}

func (p Permission) MarshalJSON() ([]byte, error) {
	for name, val := range permissionNames {
		if val == p {
			return json.Marshal(name)
		}
	}

	return nil, fmt.Errorf("permission '%d' is not a valid permission type", p)
}
