package crypto

import (
	"errors"

	"github.com/cloudflare/circl/sign/ed448"
	"github.com/slipe-fun/skid-v4/pkg/identity"
	"github.com/slipe-fun/skid-v4/pkg/protocol"
)

func VerifyRecoveryKeyRotationProof(
	publicKeys identity.PublicKeys,
	encrypted *identity.EncryptedMasterKey,
	challenge, oldAuthLookupID, newAuthLookupID string,
	proof []byte,
) (bool, error) {
	if encrypted == nil {
		return false, errors.New("encrypted master key cannot be nil")
	}

	if len(proof) != SignatureSize {
		return false, nil
	}

	version, err := protocol.Parse(encrypted.Version)
	if err != nil {
		return false, err
	}

	if err := version.Check(); err != nil {
		return false, err
	}

	message := ConcatBytes(
		version.Bytes(),
		encrypted.Ciphertext,
		encrypted.Nonce,
		encrypted.Salt,
		encrypted.Signature,
		publicKeys.MlKem768,
		publicKeys.X448,
		publicKeys.Ed448,
		[]byte(challenge),
		[]byte(oldAuthLookupID),
		[]byte(newAuthLookupID),
	)

	return ed448.Verify(publicKeys.Ed448, message, proof, version.Label("recovery_key_rotation")), nil
}
