package handler

import (
	"strconv"

	"github.com/bn-lima/goBlog/internal/pagination"
	"github.com/bn-lima/goBlog/internal/repository"
	"github.com/bn-lima/goBlog/internal/service"
	"github.com/bn-lima/goBlog/internal/validator"
	"github.com/gofiber/fiber/v3"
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
