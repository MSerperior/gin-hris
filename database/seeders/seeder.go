package seeders

import (
	"fmt"
	"gin-hris/config"
	"log"

	"gorm.io/gorm" // Using GORM as an example ORM, but works with raw SQL too
)

var db = config.ConnectDB()

// Seeder defines the contract that all specific seeders must follow
type Seeder interface {
	Seed() error
	Name() string
}

// SeedRegistry manages the collection of seeders
type SeedRegistry struct {
	db      *gorm.DB
	seeders []Seeder
}

func NewSeedRegistry() *SeedRegistry {
	return &SeedRegistry{db: db}
}

// Register adds a new seeder to the registry
func (sr *SeedRegistry) Register(s Seeder) {
	sr.seeders = append(sr.seeders, s)
}

// RunAll executes all registered seeders in the order they were added
func (sr *SeedRegistry) RunAll() {
	fmt.Println("Starting database seeding...")
	for _, seeder := range sr.seeders {
		fmt.Printf("Running seeder: %s...\n", seeder.Name())
		if err := seeder.Seed(); err != nil {
			log.Fatalf("Error running seeder %s: %v", seeder.Name(), err)
		}
		fmt.Printf("%s completed successfully.\n", seeder.Name())
	}
	fmt.Println("Seeding finished successfully!")
}
