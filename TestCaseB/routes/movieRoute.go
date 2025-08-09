package routes

import (
 "movieapi/controllers"
 "github.com/gofiber/fiber/v2"
)

func RouteInit(r *fiber.App) {

 r.Get("/listMovies", controllers.GetAllMovies)
 r.Post("/createMovies", controllers.CreateMovie)
 r.Get("/movies/:id", controllers.GetMovieByID)
 r.Patch("/movies/:id", controllers.UpdateMovie)
 r.Delete("/movies/:id", controllers.DeleteMovie)

}