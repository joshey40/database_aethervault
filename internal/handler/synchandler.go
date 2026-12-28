package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/jwtauth/v5"
	"github.com/go-chi/render"
	"github.com/joshey40/database_aethervault/internal/services"
	"go.uber.org/zap"
)

type SyncHandler struct {
	sv *services.SyncService
}

func NewSyncHandler(sv *services.SyncService) *SyncHandler {
	return &SyncHandler{
		sv: sv,
	}
}

func (h *SyncHandler) CurrVersion(w http.ResponseWriter, r *http.Request) {
	_, claims, _ := jwtauth.FromContext(r.Context())
	userfID, ok := claims["user_id"].(float64)
	if !ok {
		zap.L().Error("Could not read user_id or user_id is wrong type")
		render.Render(w, r, MakeErrResponse(500, services.ErrInternal.Error()))
		return
	}
	userID := int64(userfID)
	version, err := h.sv.CurrVersion(r.Context(), userID)
	if err != nil {
		render.Render(w, r, MakeErrResponse(500, services.ErrInternal.Error()))
		return
	}
	response := &CurrVersionResponse{
		UserVersion: version,
	}

	render.Status(r, http.StatusOK)
	render.Render(w, r, response)
}

func (h *SyncHandler) UserPush(w http.ResponseWriter, r *http.Request) {
	userVersion, err := strconv.Atoi(r.PathValue("version"))
	if err != nil {
		zap.L().Error("Version must be an integer", zap.Error(err))
		render.Render(w, r, MakeErrResponse(400, services.ErrInvalidRequest.Error()))
		return
	}
	_, claims, _ := jwtauth.FromContext(r.Context())
	userfID, ok := claims["user_id"].(float64)
	if !ok {
		zap.L().Error("Could not read and convert user_id to string")
		render.Render(w, r, MakeErrResponse(500, services.ErrInternal.Error()))
		return
	}
	userID := int64(userfID)

	pushData := &UserPushData{}
	err = render.Bind(r, pushData)
	if err != nil {
		zap.L().Error("Reading Body of UserPush api call failed", zap.Error(err))
		render.Render(w, r, MakeErrResponse(400, services.ErrInvalidRequest.Error()))
		return
	}

	err = h.sv.UserPush(r.Context(), (*services.PushObject)(pushData), userVersion, userID)
	if err != nil {
		zap.L().Debug("Error", zap.Error(err))
		render.Render(w, r, MakeErrResponse(400, services.ErrInvalidRequest.Error()))
		return
	}

	render.Status(r, http.StatusOK)
}

func (h *SyncHandler) UserPull(w http.ResponseWriter, r *http.Request) {
	userVersion, err := strconv.Atoi(r.PathValue("version"))
	if err != nil {
		zap.L().Error("Version must be an integer", zap.Error(err))
		render.Render(w, r, MakeErrResponse(400, services.ErrInvalidRequest.Error()))
		return
	}
	_, claims, _ := jwtauth.FromContext(r.Context())
	userfID, ok := claims["user_id"].(float64)
	if !ok {
		zap.L().Error("Could not read and convert user_id to string")
		render.Render(w, r, MakeErrResponse(500, services.ErrInternal.Error()))
		return
	}
	userID := int64(userfID)
	syncObject, err := h.sv.UserPull(r.Context(), userVersion, userID)
	if err != nil {
		if errors.Is(err, services.ErrNegVersion) {
			render.Render(w, r, MakeErrResponse(400, err.Error()))
		} else {
			render.Render(w, r, MakeErrResponse(500, services.ErrInternal.Error()))
		}
		return
	}

	response := &UserPullResponse{*syncObject}

	render.Status(r, http.StatusOK)
	render.Render(w, r, response)
}
