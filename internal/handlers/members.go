package handlers

import (
	"net/http"
	"strconv"
	"strings"

	jsonutil "github.com/wuelmerescobar/lab4-library/internal/json"
	"github.com/wuelmerescobar/lab4-library/internal/models"
	"github.com/wuelmerescobar/lab4-library/internal/store"
)

type MemberHandler struct {
	Store store.MemberStore
}

func (h MemberHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// /members and /members/{id}
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")

	if len(parts) == 1 && parts[0] == "members" {
		switch r.Method {
		case http.MethodGet:
			h.getAll(w, r)
		case http.MethodPost:
			h.create(w, r)
		default:
			_ = jsonutil.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	if len(parts) == 2 && parts[0] == "members" {
		id, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || id <= 0 {
			_ = jsonutil.Error(w, http.StatusBadRequest, "invalid member_id")
			return
		}

		switch r.Method {
		case http.MethodGet:
			h.get(w, r, id)
		case http.MethodPut:
			h.update(w, r, id)
		case http.MethodPatch:
			h.patch(w, r, id)
		case http.MethodDelete:
			h.delete(w, r, id)
		default:
			_ = jsonutil.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	_ = jsonutil.Error(w, http.StatusNotFound, "route not found")
}

func (h MemberHandler) create(w http.ResponseWriter, r *http.Request) {
	var in models.MemberInput
	if err := jsonutil.ReadJSON(r, &in); err != nil {
		_ = jsonutil.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if errs := in.Validate(); errs != nil {
		_ = jsonutil.WriteJSON(w, http.StatusBadRequest, jsonutil.Envelope{
			"status": "error",
			"error":  jsonutil.Envelope{"fields": errs},
		})
		return
	}

	m, err := h.Store.Insert(r.Context(), in)
	if err != nil {
		_ = jsonutil.Error(w, http.StatusInternalServerError, "failed to create member")
		return
	}

	_ = jsonutil.WriteJSON(w, http.StatusCreated, jsonutil.Envelope{
		"status": "success",
		"data":   m,
	})
}

func (h MemberHandler) get(w http.ResponseWriter, r *http.Request, id int64) {
	m, err := h.Store.Get(r.Context(), id)
	if err == store.ErrNotFound {
		_ = jsonutil.Error(w, http.StatusNotFound, "member not found")
		return
	}
	if err != nil {
		_ = jsonutil.Error(w, http.StatusInternalServerError, "failed to fetch member")
		return
	}
	_ = jsonutil.Success(w, m)
}

func (h MemberHandler) getAll(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.GetAll(r.Context())
	if err != nil {
		_ = jsonutil.Error(w, http.StatusInternalServerError, "failed to fetch members")
		return
	}
	_ = jsonutil.Success(w, list)
}

func (h MemberHandler) delete(w http.ResponseWriter, r *http.Request, id int64) {
	if err := h.Store.Delete(r.Context(), id); err == store.ErrNotFound {
		_ = jsonutil.Error(w, http.StatusNotFound, "member not found")
		return
	} else if err != nil {
		_ = jsonutil.Error(w, http.StatusInternalServerError, "failed to delete member")
		return
	}
	_ = jsonutil.Success(w, map[string]any{"deleted_member_id": id})
}

func (h MemberHandler) update(w http.ResponseWriter, r *http.Request, id int64) {
	var in models.MemberInput
	if err := jsonutil.ReadJSON(r, &in); err != nil {
		_ = jsonutil.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if errs := in.Validate(); errs != nil {
		_ = jsonutil.WriteJSON(w, http.StatusBadRequest, jsonutil.Envelope{
			"status": "error",
			"error":  jsonutil.Envelope{"fields": errs},
		})
		return
	}

	m, err := h.Store.Update(r.Context(), id, in)
	if err == store.ErrNotFound {
		_ = jsonutil.Error(w, http.StatusNotFound, "member not found")
		return
	}
	if err != nil {
		_ = jsonutil.Error(w, http.StatusInternalServerError, "failed to update member")
		return
	}
	_ = jsonutil.Success(w, m)
}

func (h MemberHandler) patch(w http.ResponseWriter, r *http.Request, id int64) {
	var p models.MemberPatch
	if err := jsonutil.ReadJSON(r, &p); err != nil {
		_ = jsonutil.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if errs := p.Validate(); errs != nil {
		_ = jsonutil.WriteJSON(w, http.StatusBadRequest, jsonutil.Envelope{
			"status": "error",
			"error":  jsonutil.Envelope{"fields": errs},
		})
		return
	}

	m, err := h.Store.Patch(r.Context(), id, p)
	if err == store.ErrNotFound {
		_ = jsonutil.Error(w, http.StatusNotFound, "member not found")
		return
	}
	if err != nil {
		_ = jsonutil.Error(w, http.StatusInternalServerError, "failed to patch member")
		return
	}
	_ = jsonutil.Success(w, m)
}
