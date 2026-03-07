package handler

import (
	"errors"
	"net/http"

	"cbt_apep/internal/http/response"
	"cbt_apep/internal/masterdata"
	"cbt_apep/internal/validation"

	"github.com/labstack/echo/v4"
)

type MasterDataHandler struct {
	service *masterdata.Service
}

func NewMasterDataHandler(service *masterdata.Service) *MasterDataHandler { return &MasterDataHandler{service: service} }

func (h *MasterDataHandler) List(table string) echo.HandlerFunc {
	return func(c echo.Context) error {
		items, err := h.service.List(c.Request().Context(), table)
		if err != nil {
			return response.Error(c, http.StatusInternalServerError, "failed to fetch data", nil)
		}
		return response.JSON(c, http.StatusOK, "ok", items, nil)
	}
}

func (h *MasterDataHandler) Get(table string) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c.Param("id"))
		if err != nil {
			return response.Error(c, http.StatusBadRequest, "invalid id", nil)
		}
		item, err := h.service.Get(c.Request().Context(), table, id)
		if err != nil {
			if errors.Is(err, masterdata.ErrNotFound) {
				return response.Error(c, http.StatusNotFound, "data not found", nil)
			}
			return response.Error(c, http.StatusInternalServerError, "failed to fetch data", nil)
		}
		return response.JSON(c, http.StatusOK, "ok", item, nil)
	}
}

func (h *MasterDataHandler) Create(table string) echo.HandlerFunc {
	return func(c echo.Context) error {
		var request masterdata.ReferenceInput
		if err := c.Bind(&request); err != nil {
			return response.Error(c, http.StatusBadRequest, "invalid request body", nil)
		}
		fields := map[string]string{"name": request.Name}
		if table == "departments" || table == "subjects" { fields["code"] = request.Code }
		if errs := validation.Required(fields); validation.HasErrors(errs) { return response.Error(c, http.StatusBadRequest, "validation error", errs) }
		actorID, requestID := actorContext(c)
		item, err := h.service.Create(c.Request().Context(), actorID, requestID, table, request)
		if err != nil {
			if errors.Is(err, masterdata.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
			return response.Error(c, http.StatusInternalServerError, "failed to create data", nil)
		}
		return response.JSON(c, http.StatusCreated, "created", item, nil)
	}
}

func (h *MasterDataHandler) Update(table string) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c.Param("id"))
		if err != nil { return response.Error(c, http.StatusBadRequest, "invalid id", nil) }
		var request masterdata.ReferenceInput
		if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
		fields := map[string]string{"name": request.Name}
		if table == "departments" || table == "subjects" { fields["code"] = request.Code }
		if errs := validation.Required(fields); validation.HasErrors(errs) { return response.Error(c, http.StatusBadRequest, "validation error", errs) }
		actorID, requestID := actorContext(c)
		item, err := h.service.Update(c.Request().Context(), actorID, requestID, table, id, request)
		if err != nil {
			if errors.Is(err, masterdata.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
			if errors.Is(err, masterdata.ErrNotFound) { return response.Error(c, http.StatusNotFound, "data not found", nil) }
			return response.Error(c, http.StatusInternalServerError, "failed to update data", nil)
		}
		return response.JSON(c, http.StatusOK, "ok", item, nil)
	}
}

func (h *MasterDataHandler) Delete(table string) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c.Param("id"))
		if err != nil { return response.Error(c, http.StatusBadRequest, "invalid id", nil) }
		actorID, requestID := actorContext(c)
		if err := h.service.Delete(c.Request().Context(), actorID, requestID, table, id); err != nil {
			if errors.Is(err, masterdata.ErrNotFound) { return response.Error(c, http.StatusNotFound, "data not found", nil) }
			return response.Error(c, http.StatusInternalServerError, "failed to delete data", nil)
		}
		return c.NoContent(http.StatusNoContent)
	}
}