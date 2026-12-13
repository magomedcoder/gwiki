package httpapi

import (
	"net/http"
	"strings"

	"github.com/magomedcoder/gwiki/internal/usecase"
	"github.com/magomedcoder/repo/pkg/httpx"
)

func (h *Handler) listUsers(c *httpx.Context) error {
	users, err := h.auth.ListUsers(c.Ctx(), actorFrom(c.R).ID)
	if err != nil {
		return h.fail(c, err)
	}

	out := make([]managedUserDTO, 0, len(users))
	for _, u := range users {
		out = append(out, toManaged(u))
	}

	return httpx.OK(c, map[string]any{"users": out})
}

func toManaged(u usecase.ManagedUser) managedUserDTO {
	return managedUserDTO{
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Admin:     u.Admin,
		Blocked:   u.Blocked,
		Self:      u.Self,
	}
}

type createUserRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	Admin     bool   `json:"admin"`
}

func (h *Handler) createUser(c *httpx.Context) error {
	req, err := httpx.BindJSON[createUserRequest](c)
	if err != nil {
		return h.bad(c, err)
	}

	err = h.auth.CreateUser(c.Ctx(), usecase.Account{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  req.Password,
		Admin:     req.Admin,
	})
	if err != nil {
		return h.failAs(c, err, "user_not_found")
	}

	return httpx.Created(c, map[string]string{"email": strings.ToLower(strings.TrimSpace(req.Email))})
}

type updateUserRequest struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Email     *string `json:"email"`
	Password  *string `json:"password"`
	Admin     *bool   `json:"admin"`
	Blocked   *bool   `json:"blocked"`
}

func (r updateUserRequest) onlyBlocked() bool {
	return r.Blocked != nil && r.FirstName == nil && r.LastName == nil && r.Email == nil && r.Password == nil && r.Admin == nil
}

func (h *Handler) updateUser(c *httpx.Context) error {
	req, err := httpx.BindJSON[updateUserRequest](c)
	if err != nil {
		return h.bad(c, err)
	}

	actor := actorFrom(c.R)
	current := strings.TrimSpace(c.Param("email"))
	if req.onlyBlocked() {
		if err := h.auth.SetBlocked(c.Ctx(), actor.ID, current, *req.Blocked); err != nil {
			return h.failAs(c, err, "user_not_found")
		}

		return c.NoContent()
	}

	users, err := h.auth.ListUsers(c.Ctx(), actor.ID)
	if err != nil {
		return h.fail(c, err)
	}

	var existing *usecase.ManagedUser
	for i := range users {
		if strings.EqualFold(users[i].Email, current) {
			existing = &users[i]
			break
		}
	}

	if existing == nil {
		return h.errorCode(c, http.StatusNotFound, "user_not_found")
	}

	account := usecase.Account{
		FirstName: pick(req.FirstName, existing.FirstName),
		LastName:  pick(req.LastName, existing.LastName),
		Email:     pick(req.Email, existing.Email),
		Password:  pick(req.Password, ""),
		Admin:     existing.Admin,
	}
	if req.Admin != nil {
		account.Admin = *req.Admin
	}

	blocked := existing.Blocked
	if req.Blocked != nil {
		blocked = *req.Blocked
	}

	if err := h.auth.UpdateUser(c.Ctx(), actor.ID, existing.Email, account, blocked); err != nil {
		return h.failAs(c, err, "user_not_found")
	}

	return c.NoContent()
}

func pick(v *string, fallback string) string {
	if v == nil {
		return fallback
	}

	return *v
}

func (h *Handler) deleteUser(c *httpx.Context) error {
	if err := h.auth.DeleteUser(c.Ctx(), actorFrom(c.R).ID, strings.TrimSpace(c.Param("email"))); err != nil {
		return h.failAs(c, err, "user_not_found")
	}

	return c.NoContent()
}
