package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

// Farmer represents a farmer in the system
type Farmer struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Name           string             `bson:"name" json:"name" binding:"required"`
	Phone          string             `bson:"phone" json:"phone" binding:"required"`
	Email          string             `bson:"email,omitempty" json:"email,omitempty"`
	Password       string             `bson:"password" json:"-"` // Never expose password in JSON
	Village        string             `bson:"village" json:"village" binding:"required"`
	District       string             `bson:"district,omitempty" json:"district,omitempty"`
	State          string             `bson:"state,omitempty" json:"state,omitempty"`
	Location       Location           `bson:"location,omitempty" json:"location,omitempty"`
	IsOrganic      bool               `bson:"isOrganic" json:"isOrganic"`
	Certifications []string           `bson:"certifications,omitempty" json:"certifications,omitempty"`
	Rating         float64            `bson:"rating" json:"rating"`
	TotalReviews   int                `bson:"totalReviews" json:"totalReviews"`
	TotalSales     int                `bson:"totalSales" json:"totalSales"`
	TotalEarnings  float64            `bson:"totalEarnings" json:"totalEarnings"`
	BankAccount    *BankAccount       `bson:"bankAccount,omitempty" json:"bankAccount,omitempty"`
	Role           string             `bson:"role" json:"role"`
	IsVerified     bool               `bson:"isVerified" json:"isVerified"`
	ProfileImage   string             `bson:"profileImage,omitempty" json:"profileImage,omitempty"`
	CreatedAt      time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time          `bson:"updatedAt" json:"updatedAt"`
}

// Location represents GPS coordinates
type Location struct {
	Lat float64 `bson:"lat" json:"lat"`
	Lng float64 `bson:"lng" json:"lng"`
}

// BankAccount represents farmer's bank details
type BankAccount struct {
	AccountNumber string `bson:"accountNumber" json:"accountNumber"`
	IFSC          string `bson:"ifsc" json:"ifsc"`
	AccountHolder string `bson:"accountHolder" json:"accountHolder"`
}

// RegisterFarmerInput represents input for farmer registration
type RegisterFarmerInput struct {
	Name      string `json:"name" binding:"required"`
	Phone     string `json:"phone" binding:"required,len=10"`
	Password  string `json:"password" binding:"required,min=6"`
	Village   string `json:"village" binding:"required"`
	District  string `json:"district"`
	State     string `json:"state"`
	IsOrganic bool   `json:"isOrganic"`
}

// LoginInput represents login credentials
type LoginInput struct {
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required,oneof=farmer consumer"`
}
