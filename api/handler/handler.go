package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ip-api/internal/dataparse"
	"ip-api/internal/logger"
	r "ip-api/internal/repository/redis"

	"go.uber.org/zap"
)

type CheckIPRequest struct {
	IP string `json:"ip"`
}

type CheckIPResponse struct {
	City      string `json:"city"`
	FromCache bool   `json:"from_cache"`
}

type GetStatsResponse struct {
	RequestsCount    int64 `json:"requests_count"`
	CacheCount       int64 `json:"cache_count"`
	APIRequestsCount int64 `json:"external_successful_requests_count"`
}

const (
	RequestsCount    = "requestsCount"
	APIRequestsCount = "external_successful_requests_count"
)

func CheckIP(db *r.RedisStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := logger.LoggerFromContext(r.Context())

		w.Header().Set("Content-Type", "application/json")

		if _, err := db.IncrementValue(RequestsCount); err != nil {
			log.Error("failed to increment requests count", zap.Error(err))
		}

		var req CheckIPRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Error("invalid request body", zap.Error(err))
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		if req.IP == "" {
			log.Warn("empty IP address in request")
			http.Error(w, "IP address is required", http.StatusBadRequest)
			return
		}

		resultRedis, err := db.GetByIP(req.IP)
		if err == nil {
			resp := CheckIPResponse{
				City:      resultRedis,
				FromCache: true,
			}

			err := json.NewEncoder(w).Encode(resp)
			if err != nil {
				log.Error("failed to encode response", zap.Error(err))
				http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
				return
			}
			return
		}

		result, totalCount := dataparse.Parse(req.IP)
		if totalCount == 0 || result == "" {
			resp := CheckIPResponse{
				City:      "",
				FromCache: false,
			}

			err = json.NewEncoder(w).Encode(resp)
			if err != nil {
				log.Error("failed to encode response", zap.Error(err))
				http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
				return
			}

			return
		}

		if err := db.Insert(req.IP, result); err != nil {
			log.Error("failed to insert into cache", zap.Error(err))
		}

		if totalCount == 5 {
			if _, err := db.IncrementValue(APIRequestsCount); err != nil {
				log.Error("failed to increment API requests count", zap.Error(err))
			}
		}

		resp := CheckIPResponse{
			City:      result,
			FromCache: false,
		}

		err = json.NewEncoder(w).Encode(resp)
		if err != nil {
			log.Error("failed to encode response", zap.Error(err))
			http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
			return
		}
	}
}

func GetStats(db *r.RedisStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := logger.LoggerFromContext(r.Context())

		w.Header().Set("Content-Type", "application/json")

		requestsCount, err := db.IncrementValue(RequestsCount)
		if err != nil {
			log.Error("failed to increment requests count", zap.Error(err))
		}

		apiRequestsCountString, err := db.GetValue(APIRequestsCount)
		if err != nil {
			apiRequestsCountString = "0"
		}
		apiRequestsCount, _ := strconv.ParseInt(apiRequestsCountString, 10, 64)

		dbCount, err := db.Count()
		if err != nil {
			log.Error("failed to get cache count", zap.Error(err))
			dbCount = 0
		}

		resp := GetStatsResponse{
			RequestsCount:    requestsCount,
			APIRequestsCount: apiRequestsCount,
			CacheCount:       dbCount,
		}

		err = json.NewEncoder(w).Encode(resp)
		if err != nil {
			log.Error("failed to encode stats response", zap.Error(err))
			http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
			return
		}
	}
}
