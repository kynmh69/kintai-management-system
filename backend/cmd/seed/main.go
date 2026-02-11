package main

import (
	"flag"
	"log"

	"golang.org/x/crypto/bcrypt"

	"github.com/hirokikayanuma/timecard-system/backend/internal/config"
	"github.com/hirokikayanuma/timecard-system/backend/internal/domain"
	"github.com/hirokikayanuma/timecard-system/backend/internal/infrastructure/database"
)

func main() {
	email := flag.String("email", "admin@example.com", "Admin user email")
	password := flag.String("password", "admin123", "Admin user password")
	name := flag.String("name", "Admin User", "Admin user name")
	flag.Parse()

	cfg := config.Load()

	db, err := database.NewConnection(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close(db)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	var existingUser domain.User
	result := db.Where("email = ?", *email).First(&existingUser)
	if result.Error == nil {
		log.Printf("User with email %s already exists", *email)
		return
	}

	adminUser := domain.User{
		Email:        *email,
		PasswordHash: string(hashedPassword),
		Name:         *name,
		Role:         domain.RoleAdmin,
	}

	if err := db.Create(&adminUser).Error; err != nil {
		log.Fatalf("Failed to create admin user: %v", err)
	}

	log.Printf("Admin user created successfully:")
	log.Printf("  Email: %s", *email)
	log.Printf("  Name: %s", *name)
	log.Printf("  Role: admin")
	log.Println("Please change the password after first login.")
}
