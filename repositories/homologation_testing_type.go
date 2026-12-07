package repositories

import (
	"context"
	"errors"

	"github.com/abisaidfarias/lbtechapi/database"
	"github.com/abisaidfarias/lbtechapi/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type IHomologationTestingTypeRepository interface {
	List() ([]models.HomologationTestingType, error)
	FindByKey(nameKey string) (*models.HomologationTestingType, error)
	MaxOrder() (int, error)
	Insert(*models.HomologationTestingType) error
}

type homologationTestingTypeRepository struct{}

func NewHomologationTestingTypeRepository() IHomologationTestingTypeRepository {
	return &homologationTestingTypeRepository{}
}

var homologationTestingTypeCollection = database.GetInstance().Collection("homologation_testing_types")

func (r *homologationTestingTypeRepository) List() ([]models.HomologationTestingType, error) {
	opts := options.Find().SetSort(bson.D{{Key: "order", Value: 1}, {Key: "_id", Value: 1}})
	cur, err := homologationTestingTypeCollection.Find(context.TODO(), bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	out := []models.HomologationTestingType{}
	if err := cur.All(context.TODO(), &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *homologationTestingTypeRepository) FindByKey(nameKey string) (*models.HomologationTestingType, error) {
	var v models.HomologationTestingType
	err := homologationTestingTypeCollection.FindOne(context.TODO(), bson.M{"name_key": nameKey}).Decode(&v)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *homologationTestingTypeRepository) MaxOrder() (int, error) {
	opts := options.FindOne().SetSort(bson.D{{Key: "order", Value: -1}})
	var v models.HomologationTestingType
	err := homologationTestingTypeCollection.FindOne(context.TODO(), bson.M{}, opts).Decode(&v)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return v.Order, nil
}

func (r *homologationTestingTypeRepository) Insert(v *models.HomologationTestingType) error {
	res, err := homologationTestingTypeCollection.InsertOne(context.TODO(), v)
	if err != nil {
		return err
	}
	if id, ok := res.InsertedID.(primitive.ObjectID); ok {
		v.ID = id
	}
	return nil
}
