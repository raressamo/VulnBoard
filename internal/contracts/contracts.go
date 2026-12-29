package contracts

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
)

const (
	RoleMember = "member"
	RoleAdmin  = "admin"
)

const actorKey = "actor"

var ErrNotFound = errors.New("not found")

type Actor struct {
	UserID int64
	Role   string
}

type ProjectSummary struct {
	ID             int64
	OwnerID        int64
	Name           string
	AcceptsReports bool
	Deleted        bool
}

type ProjectReader interface {
	ProjectByID(ctx context.Context, id int64) (ProjectSummary, error)
}

func SetActor(c *gin.Context, actor Actor) {
	c.Set(actorKey, actor)
}

func CurrentActor(c *gin.Context) (Actor, bool) {
	value, _ := c.Get(actorKey)
	actor, ok := value.(Actor)
	return actor, ok
}
