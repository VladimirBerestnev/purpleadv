package order

import (
	"net/http"
	"order-api/configs"
	"order-api/middleware"
	"order-api/pkg/models"
	"order-api/pkg/res"
	"order-api/req"
	"strconv"
)

type OrderHandlerCfg struct {
	Repo   *OrderRepository
	Config *configs.Config
}

type OrderHandler struct {
	Repo *OrderRepository
}

func NewOrderHandler(router *http.ServeMux, repo OrderHandlerCfg) {
	handler := OrderHandler{
		Repo: repo.Repo,
	}
	router.Handle("POST /order", middleware.Auth(handler.Create(), repo.Config))
	router.HandleFunc("GET /product/{id}", middleware.Auth(handler.GetById(), repo.Config))
	router.HandleFunc("GET /my-orders", middleware.Auth(handler.GetOrders(), repo.Config))
}

func (handler *OrderHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := req.HandleBody[OrderRequest](&w, r)
		if err != nil {
			return
		}
		phone := r.Context().Value("phone").(string)
		user, errGet := handler.Repo.GetByPhone(phone)
		if errGet != nil {
			http.Error(w, errGet.Error(), http.StatusBadRequest)
			return
		}

		order := models.Order{UserId: user.ID, Products: body.Products}

		createOrder, errCreate := handler.Repo.CreateOrder(&order)
		if errCreate != nil {
			http.Error(w, errCreate.Error(), http.StatusBadRequest)
			return
		}
		res.Json(w, createOrder, http.StatusCreated)
	}
}

func (handler *OrderHandler) GetById() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idString := r.PathValue("id")
		id, err := strconv.ParseUint(idString, 10, 64)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		phone := r.Context().Value("phone").(string)
		user, errGet := handler.Repo.GetByPhone(phone)
		if errGet != nil {
			http.Error(w, errGet.Error(), http.StatusBadRequest)
			return
		}

		order, err := handler.Repo.GetById(user.ID, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		res.Json(w, order, http.StatusOK)
	}
}

func (handler *OrderHandler) GetOrders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		phone := r.Context().Value("phone").(string)
		user, errGet := handler.Repo.GetByPhone(phone)
		if errGet != nil {
			http.Error(w, errGet.Error(), http.StatusBadRequest)
			return
		}

		order, err := handler.Repo.GetOrders(user.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		res.Json(w, order, http.StatusOK)
	}
}
