package controllers

import (
	"movieapi/database"
	"movieapi/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/morkid/paginate"
)

var validate = validator.New()

func GetAllMovies(c *fiber.Ctx) error {
	pg := paginate.New()

	var movies []models.Movie
	query := database.DB.Model(&models.Movie{})

	paginator := pg.With(query).Request(c.Request()).Response(&movies)

	if len(movies) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "No movies found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Movies fetched successfully",
		"data":    paginator,
	})
}

func CreateMovie(c *fiber.Ctx) error {
	var movie models.Movie
	if err := c.BodyParser(&movie); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}
	if err := validate.Struct(movie); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Validation failed",
			"error":   err.Error(),
		})
	}
	if err := database.DB.Create(&movie).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Could not create movie",
		})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Movie created successfully",
		"data":    movie,
	})
}

func GetMovieByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var movie models.Movie
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "ID cannot be empty",
		})
	}
	if err := database.DB.First(&movie, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Movie not found",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Movie fetched successfully",
		"data":    movie,
	})
}

func UpdateMovie(c *fiber.Ctx) error {
	id := c.Params("id")
	var movie models.Movie
	if err := database.DB.First(&movie, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Movie not found",
		})
	}
	if err := c.BodyParser(&movie); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}
	if err := validate.Struct(movie); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Validation failed",
			"error":   err.Error(),
		})
	}
	if err := database.DB.Save(&movie).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Could not update movie",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Movie updated successfully",
		"data":    movie,
	})
}

func DeleteMovie(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "ID cannot be empty",
		})
	}
	if err := database.DB.Delete(&models.Movie{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Could not delete movie",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Movie deleted successfully",
	})
}
