package services

import (
	"fmt"

	"github.com/abisaidfarias/lbtechapi/models"
	"github.com/abisaidfarias/lbtechapi/repositories"
	"github.com/abisaidfarias/lbtechapi/utils"
	"github.com/abisaidfarias/lbtechapi/utils/enums"
	"github.com/abisaidfarias/lbtechapi/utils/functions"
	"github.com/abisaidfarias/lbtechapi/utils/mapping"
	"github.com/abisaidfarias/lbtechapi/viewmodels/request"
	"github.com/abisaidfarias/lbtechapi/viewmodels/responses"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// IPersonService is the person service
type IPersonService interface {
	Create(*request.Person) (string, error)
	Get() ([]*responses.Person, error)
	Delete(string) (bool, error)
	Update(string, *request.Person) error
	// RequireWrite fails with ErrorForbidden unless the user's profile allows
	// writing Tracking: only they manage external responsibles.
	RequireWrite(userID string) error
}

type personService struct {
	personRepository         repositories.IPersonRepository
	deviceTrackingRepository repositories.IDeviceTrackingRepository
	userRepository           repositories.IUserRepository
}

// NewPersonService is a constructor
func NewPersonService(personRepository repositories.IPersonRepository,
	deviceTrackingRepository repositories.IDeviceTrackingRepository,
	userRepository repositories.IUserRepository) IPersonService {
	return &personService{
		personRepository:         personRepository,
		deviceTrackingRepository: deviceTrackingRepository,
		userRepository:           userRepository,
	}
}

func (s *personService) RequireWrite(userID string) error {
	user, err := s.userRepository.GetByID(userID)
	if err != nil {
		return err
	}
	profile, err := s.userRepository.GetProfileByID(user.ID)
	if err != nil {
		return err
	}
	claims := make([]models.Claim, 0, len(profile.Claims))
	for _, claim := range profile.Claims {
		claims = append(claims, models.Claim{Name: claim.Name, Allow: claim.Allow})
	}
	if !functions.HasProfileClaim(claims, enums.CanWriteTracking) {
		return fmt.Errorf("%w", utils.ErrorForbidden)
	}
	return nil
}

// Create creates a new cateogry
func (s *personService) Create(personRequest *request.Person) (string, error) {

	person, err := mapping.PersonRequestToPerson(personRequest)
	if err != nil {
		return "", err
	}
	id, err := s.personRepository.Create(person)

	if err != nil {
		return "", err
	}

	return id.Hex(), nil
}

// Get gets a list of all categories
func (s *personService) Get() ([]*responses.Person, error) {
	result, err := s.personRepository.Get()

	if err != nil {
		return nil, err
	}

	return result, nil
}
func (s *personService) Update(id string, personRequest *request.Person) error {
	personId, _ := primitive.ObjectIDFromHex(id)
	person, err := mapping.PersonRequestToPerson(personRequest)

	if err != nil {
		return err
	}
	err = s.personRepository.Update(personId, person)
	if err != nil {
		return err
	}
	return nil
}
func (s *personService) Delete(id string) (bool, error) {
	personId, _ := primitive.ObjectIDFromHex(id)

	deviceTacking, err := s.deviceTrackingRepository.GetByPerson(personId)
	if err != nil {
		return false, err
	}
	if deviceTacking != nil {
		return true, err
	}
	err = s.personRepository.Delete(personId)
	if err != nil {
		return false, err
	}
	return false, nil
}
