package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
)

func first() {
	app := fiber.New()

	//Simple route
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("get Request -> Hello, World!")
	})
	app.Post("/", func(c *fiber.Ctx) error {
		return c.SendString("POST request")
	})
	//Parameters
	// app.Get("/:param", func(c *fiber.Ctx) error {
	// 	return c.SendString("param: " + c.Params("param"))
	// })
	//optional paramters
	app.Get("/name/:name?", func(c *fiber.Ctx) error {
		if c.Params("name") != "" {
			//if we have param then this will print
			return c.SendString("Hello " + c.Params("name"))
			// => Hello john
		}
		//if there is no param then this will be written
		return c.SendString("Where is john?")
	})

	//wildcards-> this will print whatever we write after the api/
	app.Get("/api/*", func(c *fiber.Ctx) error {
		return c.SendString("API path: " + c.Params("*"))

	})

	//static files
	app.Static("/static", "./public")

	app.Listen(":3000")
}

func second() {
	app := fiber.New()

	//we can create a collection of routes using the common route "/user"
	//better alternative of app.group
	app.Route("/user", func(api fiber.Router) {
		api.Get("/", func(c *fiber.Ctx) error { return c.SendString(" User info") })
		api.Post("/", func(c *fiber.Ctx) error { return c.SendString("user created") })
		api.Get("/:id", func(c *fiber.Ctx) error { return c.SendString("X user ") })
		api.Patch("/:id", func(c *fiber.Ctx) error { return c.SendString("x user updated") })
		api.Delete("/:id", func(c *fiber.Ctx) error { return c.SendString("X user deleterd") })
	})

}

func third() {
	app := fiber.New()

	//accesing the params
	app.Get("/store/:name/:product", func(c *fiber.Ctx) error {
		name := c.Params("name")
		product := c.Params("product")

		fmt.Println(name, product)

		return c.SendStatus(fiber.StatusOK)

	})

	//donwload any  files
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Download("./public/index.html")
	})

	app.Post("/", func(c *fiber.Ctx) error {
		type Person struct {
			Name string `json:"name"`
			Age  string `json:"age"`
		}

		p := new(Person)
		//BodyParser binds the request body to a struct. It supports decoding the following content types based on the Content-Type header: application/json, application/xml, application/x-www-form-urlencoded, multipart/form-data All JSON extenstion mime types are supported (eg. application/problem+json) If none of the content types above are matched, it will return a ErrUnprocessableEntity error
		if err := c.BodyParser(p); err != nil {
			return err
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"name": p.Name,
			"age":  p.Age,
		})
	})

	log.Fatal(app.Listen(":3000"))

}

func fourth() {

	app := fiber.New()

	app.Get("/login", func(c *fiber.Ctx) error {

		//create cookie
		cookieAuth := new(fiber.Cookie)

		cookieAuth.Name = "username"
		cookieAuth.Value = "ayush215mb"
		cookieAuth.Expires = time.Now().Add(10 * time.Hour)

		cookieTheme := new(fiber.Cookie)

		cookieTheme.Name = "App_theme"
		cookieTheme.Value = "dark"

		//set cookie
		c.Cookie(cookieAuth)
		c.Cookie(cookieTheme)
		return c.SendStatus(fiber.StatusOK)
	})

	app.Get("/check", func(c *fiber.Ctx) error {

		fmt.Println("username", c.Cookies("username", "cookie not found"))
		fmt.Println("App_theme", c.Cookies("App_theme", "cookie not found"))

		return c.SendStatus(fiber.StatusOK)
	})
	log.Fatal(app.Listen(":3000"))

	app.Get("/logout", func(c *fiber.Ctx) error {
		c.ClearCookie()
		return c.SendStatus(fiber.StatusOK)
	})

}

func five() {
	app := fiber.New()

	app.Get("user/:name/:id", func(c *fiber.Ctx) error {
		name := c.Params("name")
		id, _ := c.ParamsInt("id")

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"name": name,
			"id":   id,
		})
	})

	//http://127.0.0.1:3000/queries/?sort=asc&date=today&new=true
	app.Get("/queries", func(c *fiber.Ctx) error {

		// queries := c.Queries()

		sort := c.Query("sort")
		// date, _ := strconv.Atoi(c.Query("date"))
		// new, _ := strconv.ParseBool(c.Query("new"))
		date := c.QueryInt("date")
		new := c.QueryBool("new")
		maxPrice := c.QueryFloat("maxPrice")

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"sort":     sort,
			"date":     date,
			"new":      new,
			"maxPrice": maxPrice,
		})

	})

	log.Fatal(app.Listen(":3000"))
}

func main() {
	first()
}
