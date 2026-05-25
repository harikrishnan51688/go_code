package runner

import (
	"encoding/json"
	"net/http"
)

// RunHandler handles POST /run requests.
func RunHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.Language == "" {
		jsonError(w, "field 'language' is required", http.StatusBadRequest)
		return
	}
	if req.Code == "" {
		jsonError(w, ErrEmptyCode.Error(), http.StatusBadRequest)
		return
	}

	if _, err := CategoryOf(req.Language); err != nil {
		jsonError(w, "unsupported language; supported: python, bash, node, c, cpp, java", http.StatusBadRequest)
		return
	}

	resp := Execute(r.Context(), req.Language, req.Code)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func jsonError(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}