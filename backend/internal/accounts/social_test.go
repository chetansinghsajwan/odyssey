package accounts_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/auth"
)

func googleProfile(email string, verified bool) accounts.SocialProfile {
	return accounts.SocialProfile{
		Provider: "google", Subject: uuid.NewString(), Email: email, EmailVerified: verified, Name: "Ada Lovelace",
	}
}

// TestProviderSignInCreatesThenReusesTheUser checks that a first sign-in makes the account and a
// second one, with the same provider ID, returns it.
func TestProviderSignInCreatesThenReusesTheUser(t *testing.T) {
	service, email := newService(t)
	ctx := context.Background()
	profile := googleProfile(email, true)

	first, err := service.SignInWithProvider(ctx, profile, "Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}

	if first.Email != email || first.DisplayName != "Ada Lovelace" {
		t.Fatalf("user = %+v", first)
	}

	second, err := service.SignInWithProvider(ctx, profile, "")
	if err != nil || second.ID != first.ID {
		t.Fatalf("second = %+v, %v; want user %s", second, err, first.ID)
	}
}

// TestProviderSignInLinksOnlyAVerifiedEmail checks that a provider sign-in links to an existing
// account with the same email only when the provider verified that email.
func TestProviderSignInLinksOnlyAVerifiedEmail(t *testing.T) {
	service, email := newService(t)
	ctx := context.Background()

	existing, err := service.SignUp(ctx, email, "a long enough password", "Ada", "")
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.SignInWithProvider(ctx, googleProfile(email, false), "")
	if !errors.Is(err, accounts.ErrEmailTaken) {
		t.Fatalf("unverified err = %v, want ErrEmailTaken", err)
	}

	linked, err := service.SignInWithProvider(ctx, googleProfile(email, true), "")
	if err != nil || linked.ID != existing.ID {
		t.Fatalf("verified = %+v, %v; want user %s", linked, err, existing.ID)
	}
}

// TestFlowCodeWorksOnceWithTheRightVerifier checks that a flow is claimed once, and that its
// one-time code needs the client's PKCE verifier and is burned by a wrong one.
func TestFlowCodeWorksOnceWithTheRightVerifier(t *testing.T) {
	service, email := newService(t)
	ctx := context.Background()

	user, err := service.SignInWithProvider(ctx, googleProfile(email, true), "")
	if err != nil {
		t.Fatal(err)
	}

	verifier, _ := auth.NewSessionToken()
	flow := accounts.Flow{
		State: "state-" + uuid.NewString(), Provider: "google", ProviderVerifier: "pv", Nonce: "n",
		RedirectURI: "http://localhost/cb", ClientChallenge: auth.PKCEChallenge(verifier),
	}

	err = service.StartFlow(ctx, flow)
	if err != nil {
		t.Fatal(err)
	}

	claimed, err := service.ClaimFlow(ctx, flow.State)
	if err != nil || claimed.Nonce != "n" || claimed.RedirectURI != flow.RedirectURI {
		t.Fatalf("claim = %+v, %v", claimed, err)
	}

	_, err = service.ClaimFlow(ctx, flow.State)
	if !errors.Is(err, accounts.ErrInvalidFlow) {
		t.Fatalf("second claim err = %v, want ErrInvalidFlow", err)
	}

	code, err := service.FinishFlow(ctx, flow.State, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.ExchangeFlow(ctx, code, "wrong-verifier-wrong-verifier-wrong-verifier")
	if !errors.Is(err, accounts.ErrInvalidFlow) {
		t.Fatalf("wrong verifier err = %v, want ErrInvalidFlow", err)
	}

	_, err = service.ExchangeFlow(ctx, code, verifier)
	if !errors.Is(err, accounts.ErrInvalidFlow) {
		t.Fatalf("burned code err = %v, want ErrInvalidFlow", err)
	}

	code, err = func() (string, error) {
		again := flow
		again.State = "state-" + uuid.NewString()

		if err := service.StartFlow(ctx, again); err != nil {
			return "", err
		}

		if _, err := service.ClaimFlow(ctx, again.State); err != nil {
			return "", err
		}

		return service.FinishFlow(ctx, again.State, user.ID)
	}()
	if err != nil {
		t.Fatal(err)
	}

	got, err := service.ExchangeFlow(ctx, code, verifier)
	if err != nil || got.ID != user.ID {
		t.Fatalf("exchange = %+v, %v; want user %s", got, err, user.ID)
	}
}
