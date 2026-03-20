package repository

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"polymove/erasmumu/models"
)

type OfferRepository struct {
	collection *mongo.Collection
}

type offerDocument struct {
	ID        primitive.ObjectID `bson:"_id"`
	Title     string             `bson:"title"`
	Link      string             `bson:"link"`
	City      string             `bson:"city"`
	Domain    string             `bson:"domain"`
	Salary    float64            `bson:"salary"`
	StartDate string             `bson:"startDate"`
	EndDate   string             `bson:"endDate"`
	Available bool               `bson:"available"`
}

func NewOfferRepository(collection *mongo.Collection) *OfferRepository {
	return &OfferRepository{collection: collection}
}

func (r *OfferRepository) Create(ctx context.Context, offer *models.Offer) error {
	id := primitive.NewObjectID()
	doc := offerDocument{
		ID:        id,
		Title:     offer.Title,
		Link:      offer.Link,
		City:      offer.City,
		Domain:    offer.Domain,
		Salary:    offer.Salary,
		StartDate: offer.StartDate,
		EndDate:   offer.EndDate,
		Available: offer.Available,
	}

	_, err := r.collection.InsertOne(ctx, doc)
	if err != nil {
		return err
	}

	offer.ID = id.Hex()
	return nil
}

func (r *OfferRepository) GetByID(ctx context.Context, id string) (*models.Offer, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrInvalidID
	}

	filter := bson.M{"_id": oid, "available": true}
	var doc offerDocument
	if err := r.collection.FindOne(ctx, filter).Decode(&doc); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return documentToOffer(doc), nil
}

func (r *OfferRepository) GetByDomain(ctx context.Context, domain string) ([]*models.Offer, error) {
	filter := bson.M{"domain": bson.M{"$regex": domain, "$options": "i"}, "available": true}
	return r.findMany(ctx, filter)
}

func (r *OfferRepository) GetByCity(ctx context.Context, city string) ([]*models.Offer, error) {
	filter := bson.M{"city": bson.M{"$regex": city, "$options": "i"}, "available": true}
	return r.findMany(ctx, filter)
}

func (r *OfferRepository) Update(ctx context.Context, id string, update *models.OfferUpdate) (*models.Offer, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrInvalidID
	}

	setDoc := bson.M{}
	if update.Title != nil {
		setDoc["title"] = strings.TrimSpace(*update.Title)
	}
	if update.Link != nil {
		setDoc["link"] = strings.TrimSpace(*update.Link)
	}
	if update.City != nil {
		setDoc["city"] = strings.TrimSpace(*update.City)
	}
	if update.Domain != nil {
		setDoc["domain"] = strings.TrimSpace(*update.Domain)
	}
	if update.Salary != nil {
		setDoc["salary"] = *update.Salary
	}
	if update.StartDate != nil {
		setDoc["startDate"] = strings.TrimSpace(*update.StartDate)
	}
	if update.EndDate != nil {
		setDoc["endDate"] = strings.TrimSpace(*update.EndDate)
	}
	if update.Available != nil {
		setDoc["available"] = *update.Available
	}

	if len(setDoc) == 0 {
		return nil, ErrNoFieldsToUpdate
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var doc offerDocument
	res := r.collection.FindOneAndUpdate(ctx, bson.M{"_id": oid}, bson.M{"$set": setDoc}, opts)
	if err := res.Decode(&doc); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return documentToOffer(doc), nil
}

func (r *OfferRepository) Delete(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return ErrInvalidID
	}

	res, err := r.collection.DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		return err
	}

	if res.DeletedCount == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *OfferRepository) findMany(ctx context.Context, filter bson.M) ([]*models.Offer, error) {
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	offers := make([]*models.Offer, 0)
	for cursor.Next(ctx) {
		var doc offerDocument
		if err := cursor.Decode(&doc); err != nil {
			return nil, err
		}
		offers = append(offers, documentToOffer(doc))
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return offers, nil
}

func documentToOffer(doc offerDocument) *models.Offer {
	return &models.Offer{
		ID:        doc.ID.Hex(),
		Title:     doc.Title,
		Link:      doc.Link,
		City:      doc.City,
		Domain:    doc.Domain,
		Salary:    doc.Salary,
		StartDate: doc.StartDate,
		EndDate:   doc.EndDate,
		Available: doc.Available,
	}
}
