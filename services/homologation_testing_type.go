package services

import (
	"errors"
	"strings"
	"time"

	"github.com/abisaidfarias/lbtechapi/models"
	"github.com/abisaidfarias/lbtechapi/repositories"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrTestingTypeEmpty    = errors.New("Testing type is required")
	ErrTestingTypeTooLong  = errors.New("Testing type is too long")
	ErrTestingTypeExists   = errors.New("Testing type already exists")
	ErrTestingTypeInternal = errors.New("Only internal users can add testing types")
)

// DefaultHomologationTestingTypes seeds the catalog the first time it is read.
var DefaultHomologationTestingTypes = []string{"Direct", "Triangle", "Open Market", "ATP DLC", "FTR CHILE"}

const maxTestingTypeLength = 60

type IHomologationTestingTypeService interface {
	List() ([]models.HomologationTestingType, error)
	Create(name string, userID string) (*models.HomologationTestingType, error)
}

type homologationTestingTypeService struct {
	repository     repositories.IHomologationTestingTypeRepository
	userRepository repositories.IUserRepository
}

func NewHomologationTestingTypeService(repository repositories.IHomologationTestingTypeRepository,
	userRepository repositories.IUserRepository) IHomologationTestingTypeService {
	return &homologationTestingTypeService{repository: repository, userRepository: userRepository}
}

func testingTypeKey(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

func (s *homologationTestingTypeService) List() ([]models.HomologationTestingType, error) {
	items, err := s.repository.List()
	if err != nil || len(items) > 0 {
		return items, err
	}
	for index, name := range DefaultHomologationTestingTypes {
		item := &models.HomologationTestingType{
			Name: name, NameKey: testingTypeKey(name), Order: index + 1, CreatedAt: time.Now(),
		}
		// A concurrent first read may have seeded it already.
		if err := s.repository.Insert(item); err != nil && !isDuplicateKeyError(err) {
			return nil, err
		}
	}
	return s.repository.List()
}

func (s *homologationTestingTypeService) Create(name string, userID string) (*models.HomologationTestingType, error) {
	user, err := s.userRepository.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil || !user.IsInternal {
		return nil, ErrTestingTypeInternal
	}

	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return nil, ErrTestingTypeEmpty
	}
	if len([]rune(name)) > maxTestingTypeLength {
		return nil, ErrTestingTypeTooLong
	}
	// Seed first so a new value never lands before the defaults.
	if _, err := s.List(); err != nil {
		return nil, err
	}

	key := testingTypeKey(name)
	existing, err := s.repository.FindByKey(key)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrTestingTypeExists
	}

	maxOrder, err := s.repository.MaxOrder()
	if err != nil {
		return nil, err
	}
	item := &models.HomologationTestingType{
		Name: name, NameKey: key, Order: maxOrder + 1, CreatedAt: time.Now(), CreatedBy: userID,
	}
	if err := s.repository.Insert(item); err != nil {
		if isDuplicateKeyError(err) {
			return nil, ErrTestingTypeExists
		}
		return nil, err
	}
	return item, nil
}

func isDuplicateKeyError(err error) bool {
	var writeErr mongo.WriteException
	if errors.As(err, &writeErr) {
		for _, e := range writeErr.WriteErrors {
			if e.Code == 11000 {
				return true
			}
		}
	}
	return false
}
