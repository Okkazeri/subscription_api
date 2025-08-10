package transport

import (
	"context"
	"encoding/json"
	"fmt"
	logger "github/CRUD/internal/logger/sl"
	"github/CRUD/internal/models"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type SubscriptionService interface {
	Create(ctx context.Context, s *models.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error)
	Update(ctx context.Context, s *models.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter models.SubscriptionFilter) ([]models.Subscription, error)
	GetTotalPrice(ctx context.Context, userID uuid.UUID, serviceName string, start, end time.Time) (int, error)
}

type Handler struct {
	subService SubscriptionService
}

func NewHandler(subService SubscriptionService) *Handler {
	return &Handler{subService: subService}
}

func (h *Handler) InitRouter() *mux.Router {
	r := mux.NewRouter()

	subs := r.PathPrefix("/subscriptions").Subrouter()
	{
		subs.HandleFunc("/total", h.getTotalPrice).Methods(http.MethodGet)
		subs.HandleFunc("", h.createSubscription).Methods(http.MethodPost)
		subs.HandleFunc("", h.listSubscriptions).Methods(http.MethodGet)
		subs.HandleFunc("/{id}", h.getSubscriptionByID).Methods(http.MethodGet)
		subs.HandleFunc("/{id}", h.updateSubscription).Methods(http.MethodPut)
		subs.HandleFunc("/{id}", h.deleteSubscription).Methods(http.MethodDelete)
	}

	return r
}

// @Summary      Create subscription
// @Description  Создать новую подписку
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription body models.Subscription true "Subscription object"
// @Success      201 {object} models.Subscription
// @Failure      400 {string} string "Bad Request"
// @Failure      500 {string} string "Internal Server Error"
// @Router       /subscriptions [post]
func (h *Handler) createSubscription(w http.ResponseWriter, r *http.Request) {
	var sub models.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		slog.Error("Failed to decode request body", logger.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.subService.Create(context.TODO(), &sub); err != nil {
		slog.Error("Failed to create subscription", logger.Err(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	slog.Info("Subscription created successfully", "subscription_id", sub.ID)
	w.WriteHeader(http.StatusCreated)
}

// @Summary      Get subscription by ID
// @Description  Получить подписку по ID
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id path string true "Subscription ID"
// @Success      200 {object} models.Subscription
// @Failure      400 {string} string "Bad Request"
// @Failure      404 {string} string "Not Found"
// @Router       /subscriptions/{id} [get]
func (h *Handler) getSubscriptionByID(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := uuid.Parse(idStr)
	if err != nil {
		slog.Error("Invalid subscription ID", logger.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	sub, err := h.subService.GetByID(context.TODO(), id)
	if err != nil {
		slog.Error("Failed to get subscription", "subscription_id", id, logger.Err(err))
		w.WriteHeader(http.StatusNotFound)
		return
	}

	slog.Info("Subscription retrieved successfully", "subscription_id", id)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

// @Summary      List subscriptions
// @Description  Получить список всех подписок
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Success      200 {array} models.Subscription
// @Failure      500 {string} string "Internal Server Error"
// @Router       /subscriptions [get]
func (h *Handler) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	filter := models.SubscriptionFilter{}
	q := r.URL.Query()

	if userID := q.Get("user_id"); userID != "" {
		if uid, err := uuid.Parse(userID); err == nil {
			filter.UserID = &uid
		} else {
			slog.Warn("Invalid user_id in query", "user_id", userID, logger.Err(err))
		}
	}
	if serviceName := q.Get("service_name"); serviceName != "" {
		filter.ServiceName = &serviceName
	}

	subs, err := h.subService.List(context.TODO(), filter)
	if err != nil {
		slog.Error("Failed to list subscriptions", logger.Err(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	slog.Info("Subscriptions listed successfully", "count", len(subs))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}

// @Summary      Update subscription
// @Description  Обновить подписку по ID
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id path string true "Subscription ID"
// @Param        subscription body models.Subscription true "Subscription object"
// @Success      200 {object} models.Subscription
// @Failure      400 {string} string "Bad Request"
// @Failure      404 {string} string "Not Found"
// @Router       /subscriptions/{id} [put]
func (h *Handler) updateSubscription(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := uuid.Parse(idStr)
	if err != nil {
		slog.Error("Invalid subscription ID", logger.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var sub models.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		slog.Error("Failed to decode request body", logger.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	sub.ID = id

	if err := h.subService.Update(context.TODO(), &sub); err != nil {
		slog.Error("Failed to update subscription", "subscription_id", id, logger.Err(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	slog.Info("Subscription updated successfully", "subscription_id", id)
	w.WriteHeader(http.StatusOK)
}

// @Summary      Delete subscription
// @Description  Удалить подписку по ID
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id path string true "Subscription ID"
// @Success      204 {string} string "No Content"
// @Failure      400 {string} string "Bad Request"
// @Failure      404 {string} string "Not Found"
// @Router       /subscriptions/{id} [delete]
func (h *Handler) deleteSubscription(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := uuid.Parse(idStr)
	if err != nil {
		slog.Error("Invalid subscription ID", logger.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.subService.Delete(context.TODO(), id); err != nil {
		slog.Error("Failed to delete subscription", "subscription_id", id, logger.Err(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	slog.Info("Subscription deleted successfully", "subscription_id", id)
	w.WriteHeader(http.StatusOK)
}

// @Summary      Get total subscription price
// @Description  Получить суммарную стоимость подписок за выбранный период с фильтрацией по пользователю и названию подписки
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        user_id query string true "User ID"
// @Param        service_name query string false "Service name"
// @Param        start query string true "Start date (MM-YYYY)"
// @Param        end query string true "End date (MM-YYYY)"
// @Success      200 {object} map[string]int
// @Failure      400 {string} string "Bad Request"
// @Failure      500 {string} string "Internal Server Error"
// @Router       /subscriptions/total [get]
func (h *Handler) getTotalPrice(w http.ResponseWriter, r *http.Request) {
	slog.Info("Handling getTotalPrice request", "url", r.URL.String())
	q := r.URL.Query()

	userID, err := uuid.Parse(q.Get("user_id"))
	if err != nil {
		slog.Error("Invalid user_id", logger.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(fmt.Sprintf("Error: invalid user_id: %v", err)))
		return
	}
	serviceName := q.Get("service_name")

	var start models.CustomTime
	startStr := q.Get("start_date")
	if startStr != "" {
		t, err := time.Parse("01-2006", startStr)
		if err != nil {
			slog.Error("Invalid start date", logger.Err(err))
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(fmt.Sprintf("Error: invalid start date: %v", err)))
			return
		}
		start = models.CustomTime(t)
	} else {
		slog.Error("Missing start date")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error: start date is required"))
		return
	}

	var end models.CustomTime
	if endStr := q.Get("end_date"); endStr != "" {
		t, err := time.Parse("01-2006", endStr)
		if err != nil {
			slog.Error("Invalid end date", logger.Err(err))
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(fmt.Sprintf("Error: invalid end date: %v", err)))
			return
		}
		end = models.CustomTime(t)
	} else {
		slog.Error("Missing end date")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error: end date is required"))
		return
	}

	total, err := h.subService.GetTotalPrice(context.TODO(), userID, serviceName, time.Time(start), time.Time(end))
	if err != nil {
		slog.Error("Failed to get total price", "user_id", userID, logger.Err(err))
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Error: %v", err)))
		return
	}

	slog.Info("Total price retrieved successfully", "user_id", userID, "total", total)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"total": total})
}
