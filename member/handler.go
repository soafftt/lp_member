package member

import (
	"github.com/gin-gonic/gin"
)

type MemberHandler struct{}

func NewMemberHandler() *MemberHandler {
	return &MemberHandler{}
}

func (handler *MemberHandler) GetById(ctx *gin.Context) {

}
