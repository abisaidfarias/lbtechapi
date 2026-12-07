package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// HomologationTestingType is a value of the editable Testing Type catalog.
// Homologations store the name, not the id.
type HomologationTestingType struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	Name      string             `bson:"name" json:"name"`
	NameKey   string             `bson:"name_key" json:"-"`
	Order     int                `bson:"order" json:"order"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	CreatedBy string             `bson:"created_by,omitempty" json:"-"`
}
