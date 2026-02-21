package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"test/internal/model"
	department "test/internal/service/depService"
	employee "test/internal/service/empService"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	deptSvc department.DepartmentService
	empSvc  employee.EmployeeService
}

func NewHandler(depSvc department.DepartmentService, empSvc employee.EmployeeService) *Handler {
	return &Handler{
		deptSvc: depSvc,
		empSvc:  empSvc,
	}
}

func (h *Handler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		ParentID *int   `json:"parent_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	dept, err := h.deptSvc.Create(r.Context(), req.Name, req.ParentID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dept)
}

func (h *Handler) GetDepartment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	depth, _ := strconv.Atoi(r.URL.Query().Get("depth"))
	if depth == 0 {
		depth = 1
	}

	includeEmployees := r.URL.Query().Get("include_employees") != "false"

	tree, err := h.deptSvc.Get(r.Context(), id, depth, includeEmployees)
	if err != nil {
		h.handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tree)
}

func (h *Handler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Name     *string `json:"name"`
		ParentID *int    `json:"parent_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	dept, err := h.deptSvc.Update(r.Context(), id, req.Name, req.ParentID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dept)
}

func (h *Handler) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	mode := r.URL.Query().Get("mode")
	reassignIDStr := r.URL.Query().Get("reassign_to_department_id")

	var reassignID *int
	if reassignIDStr != "" {
		parsedID, _ := strconv.Atoi(reassignIDStr)
		reassignID = &parsedID
	}

	err = h.deptSvc.Delete(r.Context(), id, model.DeleteMode(mode), reassignID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	deptID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var req model.CreateEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	emp, err := h.empSvc.Create(r.Context(), deptID, &req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(emp)
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {

	switch {
	case errors.Is(err, model.ErrDepartmentNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, model.ErrEmployeeNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, model.ErrDuplicateName):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, model.ErrSelfParent):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, model.ErrWouldCreateCycle):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, model.ErrInvalidName):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, model.ErrInvalidFullName):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, model.ErrInvalidPosition):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, model.ErrReassignTargetRequired):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
