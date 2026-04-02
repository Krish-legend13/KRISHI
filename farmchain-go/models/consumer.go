package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Consumer represents a consumer/buyer in the system
type Consumer struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Name            string             `bson:"name" json:"name" binding:"required"`
	Phone           string             `bson:"phone" json:"phone" binding:"required"`
	Email           string             `bson:"email,omitempty" json:"email,omitempty"`
	Password        string             `bson:"password" json:"-"`
	City            string             `bson:"city,omitempty" json:"city,omitempty"`
	State           string             `bson:"state,omitempty" json:"state,omitempty"`
	Location        Location           `bson:"location,omitempty" json:"location,omitempty"`
	Preferences     []string           `bson:"preferences,omitempty" json:"preferences,omitempty"`
	TotalPurchases  int                `bson:"totalPurchases" json:"totalPurchases"`
	TotalSpent      float64            `bson:"totalSpent" json:"totalSpent"`
	ReviewsGiven    int                `bson:"reviewsGiven" json:"reviewsGiven"`
	FavoriteFarmers []string           `bson:"favoriteFarmers,omitempty" json:"favoriteFarmers,omitempty"`
	Role            string             `bson:"role" json:"role"`
	ProfileImage    string             `bson:"profileImage,omitempty" json:"profileImage,omitempty"`
	CreatedAt       time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt       time.Time          `bson:"updatedAt" json:"updatedAt"`
}

// RegisterConsumerInput represents input for consumer registration
type RegisterConsumerInput struct {
	Name     string `json:"name" binding:"required"`
	Phone    string `json:"phone" binding:"required,len=10"`
	Password string `json:"password" binding:"required,min=6"`
	Email    string `json:"email"`
	City     string `json:"city"`
	State    string `json:"state"`
}
