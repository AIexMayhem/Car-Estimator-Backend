package services

import (
	"github.com/nikita-itmo-gh-acc/car_estimator_api_contracts/identity"
	"github.com/nikita-itmo-gh-acc/car_estimator_authorization/domain"
)

func CreateJWT(user *domain.User) (string, error) { return identity.Issue(user.Id) }
