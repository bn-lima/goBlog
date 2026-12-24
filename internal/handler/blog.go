package handler

import (
	"errors"
	"strconv"

	"github.com/bn-lima/goBlog/internal/pagination"
	"github.com/bn-lima/goBlog/internal/repository"
	"github.com/bn-lima/goBlog/internal/service"
	"github.com/bn-lima/goBlog/internal/validator"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
)

type BlogHandler struct {
	BlogRepository *repository.BlogRepository
}

type CreateBlogRequest struct {
	Title   string `json:"title" validate:"max=150,required"`
	Content string `json:"content" validate:"max=500,required"`
	Author  uint64
}

func (h *BlogHandler) CreateBlog(c fiber.Ctx) error {

	var createBlogRequest CreateBlogRequest

	if err := c.Bind().Body(&createBlogRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid body",
		})
	}

	if err := validator.Validate(createBlogRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err,
		})
	}

	accessToken := service.GetFormatedAccessToken(c)

	userID, err := service.GetUserIDByAccessToken(accessToken)
	createBlogRequest.Author = userID

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	createdBlog, err := h.BlogRepository.CreateBlog(
		c.Context(),
		createBlogRequest.Title,
		createBlogRequest.Content,
		createBlogRequest.Author,
	)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "blog created successfully",
		"blog":    createdBlog,
	})
}

func (h *BlogHandler) BlogsList(c fiber.Ctx) error {

	strPage := c.Query("page", "1")

	page, err := strconv.Atoi(strPage)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "page must be a valid integer",
		})
	}

	strLimit := c.Query("limit", "10")

	limit, err := strconv.Atoi(strLimit)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "limit must be a valid integer",
		})
	}

	offSet, err := pagination.CreateOffSet(page, limit)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "page or limit is out of range",
		})
	}

	blogsList, err := h.BlogRepository.BlogsList(c.Context(), limit, offSet)

	if err != nil {
		return c.SendStatus(500)
	}

	totalBlogs, err := h.BlogRepository.GetTotalBlogs(c.Context())

	if err != nil {
		return c.SendStatus(500)
	}

	next, previous, err := pagination.GeneratePaginationLinks(totalBlogs, limit, page)

	if err != nil {
		return c.SendStatus(500)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"next_page":     next,
		"previous_page": previous,
		"blogs":         blogsList,
	})

}

func (h *BlogHandler) BlogDetail(c fiber.Ctx) error {

	blogId, err := strconv.ParseUint(c.Params("id"), 10, 64)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid blog id",
		})
	}

	blog, err := h.BlogRepository.BlogDetail(c.Context(), blogId)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "blog not found",
			})
		}
		return c.SendStatus(500)

	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"blog": blog,
	})

}

func (h *BlogHandler) DeleteBlog(c fiber.Ctx) error {

	blogId, err := strconv.ParseUint(c.Params("id"), 10, 64)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	userId, err := service.GetUserIDByAccessToken(service.GetFormatedAccessToken(c))

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err,
		})
	}

	isOwner, err := h.BlogRepository.IsBlogOwner(c.Context(), blogId, userId)

	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"detail": "This blog does not exist",
			})
		}

		return c.SendStatus(500)
	}

	if !isOwner {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "you are not allowed to delete this blog",
		})
	}

	err = h.BlogRepository.DeleteBlog(c.Context(), blogId)

	if err != nil {
		return c.SendStatus(500)
	}

	return c.SendStatus(204)
}
