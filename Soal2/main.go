package main

import (
	"crypto/sha1"
	"encoding/json"
	"fmt"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/net/context"
)

// struct untuk user
type User struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// struct untuk login
type Login struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// redis client
var redisClient *redis.Client

func main() {
	// koneksi ke redis
	redisClient = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0,
	})

	// cek koneksi redis
	ctx := context.Background()
	pong, err := redisClient.Ping(ctx).Result()
	if err != nil {
		fmt.Println("Error connecting to Redis:", err)
		return
	}
	fmt.Println("Redis connection:", pong)

	// buat data dummy
	createDummyUser()

	// buat fiber app
	app := fiber.New()

	// route untuk login
	app.Post("/login", loginUser)

	// jalankan server
	fmt.Println("Server running on http://localhost:3000")
	app.Listen(":3000")
}

// fungsi buat data dummy
func createDummyUser() {
	ctx := context.Background()

	// data user seperti di soal
	user := User{
		Realname: "Aberto Doni Sianturi",
		Email:    "ddsd@gmail.com",
		Password: hashPasswordSha1("f7c3bc1d808e0 . . . 441"),
	}

	// convert ke json
	userJson, err := json.Marshal(user)
	if err != nil {
		fmt.Println("Error marshal json:", err)
		return
	}

	// simpan ke redis dengan key login_<username>
	key := "login_ddsd@gmail.com"
	err = redisClient.Set(ctx, key, userJson, 0).Err()
	if err != nil {
		fmt.Println("Error saving to redis:", err)
		return
	}

	fmt.Println("Dummy user created successfully!")
}

// fungsi hash password pake sha1
func hashPasswordSha1(password string) string {
	h := sha1.New()
	h.Write([]byte(password))
	hashed := fmt.Sprintf("%x", h.Sum(nil))
	return hashed
}

// fungsi login
func loginUser(c *fiber.Ctx) error {
	// ambil data dari request
	var loginData Login
	if err := c.BodyParser(&loginData); err != nil {
		return c.JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	// validasi input
	if loginData.Username == "" {
		return c.JSON(fiber.Map{
			"error": "Username is required",
		})
	}
	if loginData.Password == "" {
		return c.JSON(fiber.Map{
			"error": "Password is required",
		})
	}

	// cari user di redis
	ctx := context.Background()
	key := "login_" + loginData.Username
	
	result, err := redisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		return c.JSON(fiber.Map{
			"error": "User not found",
		})
	}
	if err != nil {
		return c.JSON(fiber.Map{
			"error": "Database error",
		})
	}

	// parse data user
	var user User
	err = json.Unmarshal([]byte(result), &user)
	if err != nil {
		return c.JSON(fiber.Map{
			"error": "Error parsing user data",
		})
	}

	// hash password yang diinput
	inputPasswordHash := hashPasswordSha1(loginData.Password)

	// cek password
	if user.Password != inputPasswordHash {
		return c.JSON(fiber.Map{
			"error": "Wrong password",
		})
	}

	// login berhasil
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Login successful",
		"user": fiber.Map{
			"realname": user.Realname,
			"email":    user.Email,
		},
	})
}