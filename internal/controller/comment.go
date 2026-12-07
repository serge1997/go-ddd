package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/serge1997/go-ddd/internal/application/dto/commentdto"
	"github.com/serge1997/go-ddd/internal/application/usecase/commentuc"
)

func ListCommentByPost(useCase commentuc.ListByPostUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		param := chi.URLParam(r, "postId")
		postId, err := strconv.Atoi(param)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err)
			return
		}
		result := useCase.Execute(r.Context(), postId)
		if result.IsFail() {
			respondWithError(w, http.StatusBadRequest, result.Error())
			return
		}
		responseOk(w, http.StatusOK, "comments retrieved successfully", result.Value())
	}
}

func StoreComment(useCase commentuc.CreateUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var dto commentdto.CommentCreateDTO
		if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
			respondWithError(w, http.StatusInternalServerError, err)
			return
		}
		result := useCase.Execute(r.Context(), dto)
		if result.IsFail() {
			respondWithError(w, http.StatusBadRequest, result.Error())
			return
		}
		responseOk(w, http.StatusCreated, "comment created successfully", result.Value())
	}
}
