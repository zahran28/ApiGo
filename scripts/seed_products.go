package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"zaza/internal/config"
	"zaza/internal/database"
	"zaza/internal/domain/entity"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	categories = []string{
		"Men's Apparel", "Women's Apparel", "Footwear", "Accessories", 
		"Electronics", "Home & Living", "Beauty & Care", "Sports",
	}

	productPrefixes = []string{
		"Premium", "Exclusive", "Casual", "Modern", "Classic", 
		"Urban", "Active", "Luxury", "Minimalist", "Vintage",
		"Eco-Friendly", "Handmade", "Elite", "Nomad", "Zen",
		"Cosmic", "Lunar", "Velvet", "Sleek", "Rugged",
	}

	materials = []string{
		"Cotton", "Leather", "Silk", "Denim", "Wool", 
		"Canvas", "Carbon Fiber", "Aluminum", "Ceramic", "Bamboo",
		"Recycled Plastic", "Suede", "Linen", "Titanium", "Gold-Plated",
	}

	productNames = map[string][]string{
		"Men's Apparel":   {"T-Shirt", "Polo Shirt", "Denim Jacket", "Chino Pants", "Hoodie", "Blazer", "Shorts", "Sweater", "Raincoat", "Formal Shirt"},
		"Women's Apparel": {"Floral Dress", "Silk Blouse", "Skinny Jeans", "Cardigan", "Skirts", "Crop Top", "Evening Gown", "Leggings", "Kimono", "Jumpsuit"},
		"Footwear":        {"Sneakers", "Leather Boots", "Slip-ons", "Formal Shoes", "Running Shoes", "Sandals", "Loafers", "High Heels", "Flip Flops", "Hiking Boots"},
		"Accessories":     {"Luxury Watch", "Leather Wallet", "Backpack", "Sunglasses", "Belt", "Necklace", "Tote Bag", "Earrings", "Scarf", "Fedora"},
		"Electronics":     {"Wireless Headphones", "Smartwatch", "Portable Speaker", "Powerbank", "Tablet Pro", "Mechanical Keyboard", "Camera Lens", "Drone", "E-Reader", "Monitor"},
		"Home & Living":   {"Ceramic Mug", "Scented Candle", "Cotton Towel", "Table Lamp", "Throw Blanket", "Wall Clock", "Vase", "Cushion", "Desk Organizer", "Mirror"},
		"Beauty & Care":   {"Moisturizer", "Perfume", "Serum", "Lip Balm", "Hand Cream", "Shampoo", "Face Mask", "Conditioner", "Body Scrub", "Sunscreen"},
		"Sports":          {"Yoga Mat", "Dumbbell Set", "Tracksuit", "Gym Bag", "Water Bottle", "Basketball", "Jump Rope", "Tennis Racket", "Boxing Gloves", "Cycle Helmet"},
	}

	imagePool = []string{
		"https://images.unsplash.com/photo-1523275335684-37898b6baf30",
		"https://images.unsplash.com/photo-1505740420928-5e560c06d30e",
		"https://images.unsplash.com/photo-1542291026-7eec264c27ff",
		"https://images.unsplash.com/photo-1525966222134-fcfa99b8ae77",
		"https://images.unsplash.com/photo-1572635196237-14b3f281503f",
		"https://images.unsplash.com/photo-1584917865442-de89df76afd3",
		"https://images.unsplash.com/photo-1491553895911-0055eca6402d",
		"https://images.unsplash.com/photo-1560769629-975ec94e6a86",
		"https://images.unsplash.com/photo-1511499767390-a7335958638b",
		"https://images.unsplash.com/photo-1595341888016-a392ef81b7de",
		"https://images.unsplash.com/photo-1511707171634-5f897ff02aa9",
		"https://images.unsplash.com/photo-1526170315873-6a5a7be9950b",
		"https://images.unsplash.com/photo-1585333127302-d292374c67ef",
		"https://images.unsplash.com/photo-1485955900006-10f4d324d411",
		"https://images.unsplash.com/photo-1503602642458-232111445657",
		"https://images.unsplash.com/photo-1524678606370-a47ad25cb82a",
		"https://images.unsplash.com/photo-1507764923504-cd90bf7da772",
		"https://images.unsplash.com/photo-1544117518-3baf7f31310c",
		"https://images.unsplash.com/photo-1553062407-98eeb64c6a62",
		"https://images.unsplash.com/photo-1556228453-efd6c1ff04f6",
		"https://images.unsplash.com/photo-1512436991641-6745cdb1723f",
		"https://images.unsplash.com/photo-1521572163474-6864f9cf17ab",
		"https://images.unsplash.com/photo-1509042239860-f550ce710b93",
		"https://images.unsplash.com/photo-1513188732907-5f732b831ca8",
		"https://images.unsplash.com/photo-1562157873-818bc0726f68",
	}
)

func main() {
	cfg := config.Load()
	
	// Create raw SQL connection
	sqlDB, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer sqlDB.Close()

	// Initialize GORM
	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("Failed to initialize GORM: %v", err)
	}

	fmt.Println("🚀 Starting 1000 DIFFERENT product seeding...")

	rand.Seed(time.Now().UnixNano())

	// 1. Create or Get Categories
	categoryMap := make(map[string]uuid.UUID)
	for _, catName := range categories {
		var cat entity.Category
		slug := strings.ToLower(strings.ReplaceAll(catName, "'s ", "-"))
		slug = strings.ToLower(strings.ReplaceAll(slug, " ", "-"))
		slug = strings.ToLower(strings.ReplaceAll(slug, "&", "and"))

		err := gormDB.Where("slug = ?", slug).First(&cat).Error
		if err != nil {
			cat = entity.Category{
				ID:              uuid.New(),
				Name:            catName,
				Slug:            slug,
				Description:     fmt.Sprintf("All kinds of %s products for your daily needs.", catName),
				MetaTitle:       catName + " | ZAZA",
				MetaDescription: "Shop our collection of " + catName,
				IsFeatured:      rand.Intn(2) == 1,
			}
			gormDB.Create(&cat)
		}
		categoryMap[catName] = cat.ID
	}

	// 2. Generate 1000 UNIQ Products
	batchSize := 100
	for i := 0; i < 1000; i += batchSize {
		var batch []entity.Product
		for j := 0; j < batchSize; j++ {
			catName := categories[rand.Intn(len(categories))]
			prefix := productPrefixes[rand.Intn(len(productPrefixes))]
			material := materials[rand.Intn(len(materials))]
			baseName := productNames[catName][rand.Intn(len(productNames[catName]))]
			
			// Format: Premium Cotton T-Shirt 101
			fullName := fmt.Sprintf("%s %s %s %d", prefix, material, baseName, i+j+1)
			slug := strings.ToLower(strings.ReplaceAll(fullName, " ", "-"))
			catID := categoryMap[catName]
			
			price := float64(rand.Intn(1000)+50) * 1000 // 50k to 1050k
			originalPrice := price
			if rand.Intn(3) == 0 { // 33% chance of discount
				originalPrice = price * 1.2
			}

			// Generate Sizes and Stocks
			var sizes []map[string]interface{}
			totalStock := 0
			if catName == "Footwear" {
				for s := 38; s <= 45; s++ {
					stk := rand.Intn(50) + 10
					sizes = append(sizes, map[string]interface{}{"name": fmt.Sprintf("%d", s), "stock": stk})
					totalStock += stk
				}
			} else if strings.Contains(catName, "Apparel") {
				for _, s := range []string{"S", "M", "L", "XL", "XXL"} {
					stk := rand.Intn(50) + 10
					sizes = append(sizes, map[string]interface{}{"name": s, "stock": stk})
					totalStock += stk
				}
			} else {
				stk := rand.Intn(100) + 20
				sizes = append(sizes, map[string]interface{}{"name": "One Size", "stock": stk})
				totalStock = stk
			}
			attrMap := map[string]interface{}{"sizes": sizes}
			attrJSON, _ := json.Marshal(attrMap)

			// Generate 2-9 Image URLs
			numImages := rand.Intn(8) + 2
			var images []string
			imgPoolIndices := rand.Perm(len(imagePool))
			for k := 0; k < numImages; k++ {
				idx := imgPoolIndices[k%len(imagePool)]
				// Add variations by appending unsplash params
				imgURL := fmt.Sprintf("%s?auto=format&fit=crop&q=80&w=800&sig=%d", imagePool[idx], i+j+k)
				images = append(images, imgURL)
			}
			imgJSON, _ := json.Marshal(images)

			product := entity.Product{
				ID:              uuid.New(),
				CategoryID:      &catID,
				SKU:             fmt.Sprintf("%s-%s-%04d", strings.ToUpper(catName[:2]), strings.ToUpper(material[:2]), i+j+1),
				Name:            fullName,
				Slug:            slug,
				Description:     fmt.Sprintf("Experience the luxury of our %s %s. Crafted from high-grade %s, this %s is part of our limited %s edition.", prefix, baseName, material, baseName, prefix),
				Price:           price,
				OriginalPrice:   originalPrice,
				Stock:           totalStock,
				Weight:          rand.Intn(2000) + 200, // 200g to 2.2kg
				Attributes:      attrJSON,
				Images:          imgJSON,
				IsActive:        true,
				MetaTitle:       fullName + " | ZAZA Official",
				MetaDescription: "Shop the latest " + fullName + ". Best quality materials for your satisfaction.",
			}
			
			batch = append(batch, product)
		}
		
		if err := gormDB.CreateInBatches(batch, batchSize).Error; err != nil {
			log.Printf("Error seeding batch starting at %d: %v", i, err)
		} else {
			fmt.Printf("✅ Seeded different products %d-%d\n", i+1, i+batchSize)
		}
	}

	fmt.Println("✨ Seeding completed! 1000 DIFFERENT products successfully added.")
}
