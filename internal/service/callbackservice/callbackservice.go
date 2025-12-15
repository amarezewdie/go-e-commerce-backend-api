package callbackservice

import (
	"net/http"
)

type CallbackService interface {
	PaymentCallback(w http.ResponseWriter, r *http.Request)
}
