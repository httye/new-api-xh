package controller

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
)

type createInvitationCodesRequest struct {
	Count       int    `json:"count"`
	Note        string `json:"note"`
	ExpiredTime int64  `json:"expired_time"`
}

type updateInvitationCodeRequest struct {
	Id          int     `json:"id"`
	Status      *int    `json:"status"`
	Note        *string `json:"note"`
	ExpiredTime *int64  `json:"expired_time"`
}

func SearchInvitationCodes(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	keyword := c.Query("keyword")
	status := c.Query("status")
	invitationCodes, total, err := model.SearchInvitationCodes(keyword, status, pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(invitationCodes)
	common.ApiSuccess(c, pageInfo)
}

func CreateInvitationCodes(c *gin.Context) {
	var request createInvitationCodesRequest
	if err := common.DecodeJson(c.Request.Body, &request); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	codes, err := model.GenerateInvitationCodes(request.Count, request.Note, request.ExpiredTime, c.GetInt("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAudit(c, "invitation_code.create", map[string]any{
		"count":        len(codes),
		"expired_time": request.ExpiredTime,
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    gin.H{"codes": codes},
	})
}

func UpdateInvitationCode(c *gin.Context) {
	var request updateInvitationCodeRequest
	if err := common.DecodeJson(c.Request.Body, &request); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if request.Id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if request.Note != nil && strings.TrimSpace(*request.Note) == "" {
		request.Note = nil
	}
	err := model.UpdateInvitationCode(request.Id, request.Status, request.Note, request.ExpiredTime)
	if err != nil {
		if errors.Is(err, model.ErrInvitationCodeUsed) {
			common.ApiErrorT(c, "This invitation code has already been used")
			return
		}
		common.ApiError(c, err)
		return
	}
	recordManageAudit(c, "invitation_code.update", map[string]any{"id": request.Id})
	common.ApiSuccess(c, nil)
}

func DeleteInvitationCode(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if err := model.DeleteInvitationCodeById(id); err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAudit(c, "invitation_code.delete", map[string]any{"id": id})
	common.ApiSuccess(c, nil)
}

func BatchDeleteInvitationCodes(c *gin.Context) {
	var request struct {
		Ids []int `json:"ids"`
	}
	if err := common.DecodeJson(c.Request.Body, &request); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	deleted, err := model.BatchDeleteInvitationCodes(request.Ids)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAudit(c, "invitation_code.delete_batch", map[string]any{"count": deleted})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    deleted,
	})
}
