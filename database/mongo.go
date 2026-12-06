package database

import (
	"context"
	"log"
	"sync"

	"github.com/abisaidfarias/lbtechapi/config"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"gopkg.in/mgo.v2/bson"
)

var lock = &sync.Mutex{}

var instance *mongo.Database

// GetInstance returns the unique database instance
func GetInstance() *mongo.Database {
	if instance == nil {
		lock.Lock()
		defer lock.Unlock()
		if instance == nil {
			instance = initDB()
		}
	}

	return instance
}

//Conn on mongo
func initDB() *mongo.Database {

	clientOpts := options.Client().ApplyURI(config.GetValue("MONGO_URI"))

	client, err := mongo.Connect(context.TODO(), clientOpts)
	collation := options.Collation{
		Strength:        2,
		Locale:          "es",
		CaseLevel:       false,
		CaseFirst:       "off",
		NumericOrdering: false,
		Alternate:       "non-ignorable",
		MaxVariable:     "punct",
		Normalization:   false,
		Backwards:       false,
	}

	if err != nil {
		log.Fatal(err)
	}

	err = client.Ping(context.TODO(), nil)
	if err != nil {
		log.Fatal(err)
	}

	database := client.Database(config.GetValue("MONGO_DB"))

	indexEmail := mongo.IndexModel{
		Keys: bson.M{
			"email": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexCode := mongo.IndexModel{
		Keys: bson.M{
			"code": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexTestPlanName := mongo.IndexModel{
		Keys: bson.M{
			"name": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexTestCategoryName := mongo.IndexModel{
		Keys: bson.M{
			"name": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexProfileName := mongo.IndexModel{
		Keys: bson.M{
			"name": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexCompanyName := mongo.IndexModel{
		Keys: bson.M{
			"name": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexBrandName := mongo.IndexModel{
		Keys: bson.M{
			"name": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexCountryName := mongo.IndexModel{
		Keys: bson.M{
			"name": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexDeviceCommercialName := mongo.IndexModel{
		Keys: bson.M{
			"commercial_model": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexDeviceTechnicalName := mongo.IndexModel{
		Keys: bson.M{
			"technical_model": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation).SetName("uniq_device_technical_model"),
	}
	indexPrinterSerial := mongo.IndexModel{
		Keys: bson.M{
			"serial": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexLocationName := mongo.IndexModel{
		Keys: bson.M{
			"name": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}

	indexImei := mongo.IndexModel{
		Keys: bson.M{
			"imei": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexPersonName := mongo.IndexModel{
		Keys: bson.M{
			"name": 1,
		}, Options: options.Index().SetUnique(true).SetCollation(&collation),
	}
	indexMultibandaCompanyDeviceSoftwareOs := mongo.IndexModel{
		Keys: bson.M{
			"company":          1,
			"device":           1,
			"software_version": 1,
			"os_version":       1,
		}, Options: options.Index().SetUnique(true).SetName("uniq_multibanda_company_device_sw_os"),
	}
	indexShipmentControlMultibanda := mongo.IndexModel{
		Keys: bson.M{
			"multibanda": 1,
		},
	}
	indexShipmentControlCompanyCreated := mongo.IndexModel{
		Keys: bson.M{
			"company":      1,
			"created_date": -1,
		},
	}
	database.Collection("users").Indexes().CreateOne(context.Background(), indexEmail)
	database.Collection("test_cases").Indexes().CreateOne(context.Background(), indexCode)
	database.Collection("test_categories").Indexes().CreateOne(context.Background(), indexTestCategoryName)
	database.Collection("test_plans").Indexes().CreateOne(context.Background(), indexTestPlanName)
	database.Collection("profiles").Indexes().CreateOne(context.Background(), indexProfileName)
	database.Collection("companies").Indexes().CreateOne(context.Background(), indexCompanyName)
	database.Collection("brands").Indexes().CreateOne(context.Background(), indexBrandName)
	database.Collection("countries").Indexes().CreateOne(context.Background(), indexCountryName)
	database.Collection("devices").Indexes().CreateOne(context.Background(), indexDeviceCommercialName)
	database.Collection("devices").Indexes().CreateOne(context.Background(), indexDeviceTechnicalName)
	database.Collection("printers").Indexes().CreateOne(context.Background(), indexPrinterSerial)
	database.Collection("locations").Indexes().CreateOne(context.Background(), indexLocationName)
	database.Collection("device_trackings").Indexes().CreateOne(context.Background(), indexImei)
	database.Collection("persons").Indexes().CreateOne(context.Background(), indexPersonName)
	database.Collection("multibandas").Indexes().CreateOne(context.Background(), indexMultibandaCompanyDeviceSoftwareOs)
	database.Collection("shipment_controls").Indexes().CreateOne(context.Background(), indexShipmentControlMultibanda)
	database.Collection("shipment_controls").Indexes().CreateOne(context.Background(), indexShipmentControlCompanyCreated)
	// IMEI Validator: every IMEI is stored once.
	database.Collection("imei_records").Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{Keys: bson.M{"imei": 1}, Options: options.Index().SetUnique(true).SetName("uniq_imei_records_imei")},
		{Keys: primitive.D{{Key: "batch_id", Value: 1}, {Key: "_id", Value: 1}}, Options: options.Index().SetName("imei_records_batch")},
		{Keys: bson.M{"serial": 1}, Options: options.Index().SetName("imei_records_serial_ci").
			SetCollation(&options.Collation{Locale: "en", Strength: 2})},
		// Partial: records saved before device_slot existed are not indexed.
		{Keys: bson.M{"device_slot": 1}, Options: options.Index().SetUnique(true).SetName("uniq_imei_records_device_slot").
			SetPartialFilterExpression(bson.M{"device_slot": bson.M{"$exists": true}})},
	})
	// Device catalogs: a value is unique per category (case-insensitive key).
	database.Collection("device_catalog_values").Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{Keys: primitive.D{{Key: "category", Value: 1}, {Key: "value_key", Value: 1}}, Options: options.Index().SetUnique(true).SetName("uniq_device_catalog_category_value")},
		{Keys: primitive.D{{Key: "category", Value: 1}, {Key: "order", Value: 1}}, Options: options.Index().SetName("device_catalog_category_order")},
	})
	// Homologation testing types: unique name (case-insensitive key).
	database.Collection("homologation_testing_types").Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{Keys: primitive.D{{Key: "name_key", Value: 1}}, Options: options.Index().SetUnique(true).SetName("uniq_homologation_testing_type_name")},
	})
	database.Collection("imei_batches").Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{Keys: primitive.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}, Options: options.Index().SetName("imei_batches_created")},
		{Keys: bson.M{"code": 1}, Options: options.Index().SetUnique(true).SetName("uniq_imei_batches_code")},
	})
	indexPasswordTokenHash := mongo.IndexModel{
		Keys: bson.M{
			"token_hash": 1,
		},
		Options: options.Index().SetUnique(true),
	}
	indexPasswordTokenTTL := mongo.IndexModel{
		Keys: bson.M{
			"expires_at": 1,
		},
		Options: options.Index().SetExpireAfterSeconds(0),
	}
	database.Collection("password_tokens").Indexes().CreateOne(context.Background(), indexPasswordTokenHash)
	database.Collection("password_tokens").Indexes().CreateOne(context.Background(), indexPasswordTokenTTL)
	return database
}
func GetMongoDBClient() *mongo.Client {

	return instance.Client()
}
