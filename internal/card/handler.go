package card

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/bin-profiles", h.ListBINProfiles)
	r.Get("/bin-profiles/{bin}", h.GetBINProfileByPrefix)
	r.Get("/dashboard", h.GetDashboardStats)

	r.Post("/validate-card", h.ValidateCard)
	r.Get("/validations", h.ListValidations)
	r.Get("/validations/export/csv", h.ExportValidationsCSV)
	r.Get("/validations/{id}", h.GetValidationByID)




	//r.Get("/validations", h.ListValidations)
	//r.Get("/validations/{id}", h.GetValidationByID)
	r.Delete("/validations/{id}", h.DeleteValidationByID)
	r.Delete("/validations", h.ClearValidationHistory)
}

func (h *Handler) ListBINProfiles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	profiles, err := h.service.ListBINProfiles(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list BIN profiles")
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"data": profiles,
	})
}

func (h *Handler) GetBINProfileByPrefix(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	bin := chi.URLParam(r, "bin")
	if len(bin) < 6 {
		writeJSONError(w, http.StatusBadRequest, "BIN prefix must be at least 6 digits")
		return
	}

	profile, err := h.service.GetBINProfileByPrefix(r.Context(), bin)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "BIN profile not found")
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"data": profile,
	})
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(map[string]any{
		"error": message,
	})
}


func (h *Handler) ValidateCard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req ValidateCardRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := h.service.ValidateCard(r.Context(), req)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to validate card")
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"data": result,
	})
}


func (h *Handler) ListValidations(w http.ResponseWriter, r *http.Request) {
	limit := parsePositiveInt(r.URL.Query().Get("limit"), 20)
	offset := parseNonNegativeInt(r.URL.Query().Get("offset"), 0)

	status := strings.ToLower(strings.TrimSpace(
		r.URL.Query().Get("status"),
	))

	riskLevel := strings.ToLower(strings.TrimSpace(
		r.URL.Query().Get("risk_level"),
	))

	countryCode := strings.ToUpper(strings.TrimSpace(
		r.URL.Query().Get("country"),
	))

	if status != "" && status != "approved" && status != "declined" {
		writeJSONError(
			w,
			http.StatusBadRequest,
			"status must be approved or declined",
		)
		return
	}

	filters := ValidationFilters{
		Search: strings.TrimSpace(
			r.URL.Query().Get("search"),
		),
		Status:      status,
		RiskLevel:   riskLevel,
		CountryCode: countryCode,
		Limit:       limit,
		Offset:      offset,
	}

	result, err := h.service.ListValidations(r.Context(), filters)
	if err != nil {
		writeJSONError(
			w,
			http.StatusInternalServerError,
			"failed to list validations",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

json.NewEncoder(w).Encode(map[string]any{
	"data": result.Items,
	"pagination": map[string]any{
		"total":  result.Total,
		"limit":  result.Limit,
		"offset": result.Offset,
	},
})}

func (h *Handler) GetDashboardStats(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")

	stats, err := h.service.GetDashboardStats(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to load dashboard stats")
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"data": stats,
	})
}

func(h *Handler) GetValidationByID(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")

	idParam := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, http.StatusBadRequest, "validation ID must be a positive number")
		return
	}

	validation, err := h.service.GetValidationByID(r.Context(), id)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "validation not found")
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"data": validation,
})}


func parsePositiveInt(value string, fallback int) int {
	number, err := strconv.Atoi(value)
	if err != nil || number <= 0 {
		return fallback
	}

	return number
}

func parseNonNegativeInt(value string, fallback int) int {
	number, err := strconv.Atoi(value)
	if err != nil || number < 0 {
		return fallback
	}

	return number
}


func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}


func(h *Handler) DeleteValidationByID(w http.ResponseWriter, r *http.Request){
	idParam := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idParam, 10, 64)

	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "validation ID must be a positive number",)
		return
	}

	err = h.service.DeleteValidationByID(r.Context(), id)
	if err != nil {
		writeJSON(
			w,
		http.StatusNotFound,
		"validation not found",)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "validation deleted successfully",
		"id": id,
	})
}


func (h *Handler) ClearValidationHistory(w http.ResponseWriter, r *http.Request) {
	confirm := strings.ToLower(
		strings.TrimSpace(r.URL.Query().Get("confirm")),
	)

	if confirm != "true" {
		writeJSONError(
			w,
			http.StatusBadRequest,
			"confirm=true is required to clear validation history",
		)
		return
	}

	deletedCount, err := h.service.ClearValidationHistory(r.Context())
	if err != nil {
		writeJSONError(
			w,
			http.StatusInternalServerError,
			"failed to clear validation history",
		)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":       "validation history cleared successfully",
		"deleted_count": deletedCount,
	})
}


func (h *Handler) ExportValidationsCSV(w http.ResponseWriter, r *http.Request){
	status := strings.ToLower(
		strings.TrimSpace(r.URL.Query().Get("status")),
	)

	riskLevel := strings.ToLower(
		strings.TrimSpace(r.URL.Query().Get("risk_level")),
	)

	countryCode := strings.ToUpper(
		strings.TrimSpace(r.URL.Query().Get("country")),
	)

	if status != "" && status != "approved" && status != "declined" {
		writeJSON(w,
		http.StatusBadRequest,
		"status must be approved or declined",)
		return
	}

	filters := ValidationFilters{
		Search: strings.TrimSpace(
			r.URL.Query().Get("search"),
		),
		Status: status,
		RiskLevel: riskLevel,
		CountryCode: countryCode,
	}

	validations, err := h.service.ExportValidations(
		r.Context(),
		filters,
	)
	if err != nil {
		writeJSON(w,
		http.StatusInternalServerError,
		"failed to export validation",
	)
	return
	}

	filename := "cardcheck-validation.csv"

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set(
		"Content-Disposition",
		fmt.Sprintf(`attachment; filename="%s"`, filename),
	)

	writer := csv.NewWriter(w)
	defer writer.Flush()

	header := []string{
		"ID",
		"Cardholder Name",
		"Masked Card",
		"Bank",
		"Brand",
		"Country",
		"Country Code",
		"Amount",
		"Valid",
		"Approved",
		"Risk Score",
		"Risk Level",
		"Reason",
		"Transaction ID",
		"Created At",
	}

	if err := writer.Write(header); err != nil {
		return
	}

	for _, validation := range validations {
		record := []string{
			strconv.FormatInt(validation.ID, 10),
			validation.CardholderName,
			validation.MaskedCard,
			validation.BankName,
			validation.CardBrand,
			validation.CountryName,
			validation.CountryISOCode,
			strconv.FormatFloat(validation.Amount, 'f', 2, 64),
			strconv.FormatBool(validation.Valid),
			strconv.FormatBool(validation.Approved),
			strconv.Itoa(validation.RiskScore),
			validation.RiskLevel,
			validation.Reason,
			validation.TransactionID,
			validation.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		if err := writer.Write(record); err != nil{
			return
		}
	}

}





