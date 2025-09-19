package main

import (
    "fmt"
    "github.com/gofiber/fiber/v2"
    "math"
    "strconv"
)

func f(n int) int {
    faktorial := 1
    for i := 2; i <= n; i++ {
        faktorial *= i
    }
    duaPangkatN := math.Pow(2, float64(n))
    return int(math.Ceil(float64(faktorial) / duaPangkatN))
}

func main() {
    app := fiber.New()

    app.Get("/f/:n", func(c *fiber.Ctx) error {
        nStr := c.Params("n")
        n, err := strconv.Atoi(nStr)
        if err != nil {
            return c.Status(400).SendString("Parameter n harus berupa angka")
        }
        result := f(n)
        return c.SendString(fmt.Sprintf("f(%d) = %d", n, result))
    })

    app.Listen(":3000")
}