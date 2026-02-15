package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/repkarepp/mc-kalak-backend/dto"
	"github.com/repkarepp/mc-kalak-backend/response"
	"github.com/repkarepp/mc-kalak-backend/service"
)

type (
	IUploadHandler interface {
		Upload(ctx *gin.Context)
	}

	uploadHandler struct {
		uploadService service.IUploadService
	}
)

func NewUploadHandler(uploadService service.IUploadService) *uploadHandler {
	return &uploadHandler{
		uploadService: uploadService,
	}
}

func (uh *uploadHandler) Upload(ctx *gin.Context) {
	file, err := ctx.FormFile("screenshot")
	if err != nil {
		res := response.BuildResponseFailed(
			dto.MESSAGE_FAILED_NO_FILES_UPLOADED,
			dto.ErrNoFilesUploaded.Error(),
			nil,
		)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	uploadedURL, err := uh.uploadService.Upload(ctx, file)
	if err != nil {
		res := response.BuildResponseFailed(
			dto.MESSAGE_FAILED_UPLOAD_FILES,
			err.Error(),
			nil,
		)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, res)
		return
	}

	res := response.BuildResponseSuccess(
		dto.MESSAGE_SUCCESS_UPLOAD_FILE,
		uploadedURL,
	)
	ctx.JSON(http.StatusOK, res)
}
