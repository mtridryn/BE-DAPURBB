package seeders

import (
	"log"

	"gorm.io/gorm"

	"be-dapurbundabahagia/model"
	"be-dapurbundabahagia/utils"
)

// RunSeeder inserts initial users, categories, products and stocks.
// It is written defensively to avoid type-mismatch issues across different model definitions.
func RunSeeder(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	// create admin & cashier with hashed password
	adminPass, _ := utils.HashPassword("admin123")
	cashierPass, _ := utils.HashPassword("kasir123")

	admin := model.User{Email: "admin@resto.test", PasswordHash: adminPass, Name: "Admin Utama", Role: "admin"}
	cashier := model.User{Email: "kasir@resto.test", PasswordHash: cashierPass, Name: "Kasir 1", Role: "cashier"}

	if err := db.FirstOrCreate(&admin, model.User{Email: admin.Email}).Error; err != nil {
		return err
	}
	if err := db.FirstOrCreate(&cashier, model.User{Email: cashier.Email}).Error; err != nil {
		return err
	}

	// create default categories
	categoryNames := []string{"Makanan Utama", "Appetizer", "Minuman"}
	for _, name := range categoryNames {
		c := model.Category{Name: name}
		if err := db.FirstOrCreate(&c, model.Category{Name: name}).Error; err != nil {
			return err
		}
	}

	// Create a sample product only if none exist
	var count int64
	if err := db.Model(&model.Product{}).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		// find the category record to link
		var cat model.Category
		if err := db.Where("name = ?", "Makanan Utama").First(&cat).Error; err != nil {
			// if category not found, create it
			cat = model.Category{Name: "Makanan Utama"}
			if err := db.Create(&cat).Error; err != nil {
				return err
			}
		}

		// create product without assuming CategoryID field type
		p := model.Product{Name: "Nasi Goreng Spesial", Description: "Nasi goreng khas", Price: 30000}
		if err := db.Create(&p).Error; err != nil {
			return err
		}

		// update category_id using column name (works even if model field type differs)
		if err := db.Model(&p).Update("category_id", cat.ID).Error; err != nil {
			// not fatal; just log
			log.Println("warning: could not update category_id for product:", err)
		}

		// create stock using the product's ID as stored in DB
		stock := model.Stock{ProductID: uint(p.ID), Quantity: 100}
		if err := db.Create(&stock).Error; err != nil {
			return err
		}
	}

	log.Println("seeder done")
	return nil
}
