package handler

import (
	"go.uber.org/zap"
	"net/http"
)

func (h *SubHandler) validateMethod(w http.ResponseWriter, r *http.Request, op string, expectedMethod string) bool {
	if r.Method != expectedMethod {
		h.zapLogger.Error("Invalid request method",
			zap.String("expected", expectedMethod),
			zap.String("got", r.Method),
			zap.String("location", op))
		http.Error(w, "Invalid Request Method", http.StatusBadRequest)
		return false
	}
	return true
}

func (h *SubHandler) validateHeader(w http.ResponseWriter, r *http.Request, op string, expectedHeader string) bool {
	if r.Header.Get("Content-Type") != expectedHeader {
		h.zapLogger.Error("Invalid content type",
			zap.String("expected", expectedHeader),
			zap.String("got", r.Header.Get("Content-Type")),
			zap.String("location", op))
		http.Error(w, "Invalid Content Type", http.StatusUnsupportedMediaType)
		return false
	}
	return true
}
