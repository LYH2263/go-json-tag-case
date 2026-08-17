package apiuser

type User struct {
	ID string `json:"UserID"` // BUG: wrong tag
}
