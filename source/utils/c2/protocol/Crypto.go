package protocol

import "crypto/aes"
import "crypto/cipher"
import "crypto/ecdh"
import "crypto/rand"
import "crypto/sha256"
import "encoding/base64"
import "fmt"

type Crypto struct {
	private *ecdh.PrivateKey
	public  *ecdh.PublicKey
}

func NewCrypto() (*Crypto, error) {

	private, err0 := ecdh.X25519().GenerateKey(rand.Reader)

	if err0 == nil {
		return &Crypto{
			private: private,
			public:  private.PublicKey(),
		}, nil
	} else {
		return nil, fmt.Errorf("protocol.NewCrypto: Cannot generate key pair.")
	}

}

func CryptoFromPrivateKey(encoded string) (*Crypto, error) {

	buffer, err0 := base64.RawStdEncoding.DecodeString(encoded)

	if err0 == nil {

		private, err1 := ecdh.X25519().NewPrivateKey(buffer)

		if err1 == nil {
			return &Crypto{
				private: private,
				public:  private.PublicKey(),
			}, nil
		} else {
			return nil, fmt.Errorf("protocol.CryptoFromPrivateKey: Invalid private key.")
		}

	} else {
		return nil, fmt.Errorf("protocol.CryptoFromPrivateKey: Invalid encoding.")
	}

}

func (crypto *Crypto) PrivateKeyString() string {

	if crypto != nil && crypto.private != nil {
		return base64.RawStdEncoding.EncodeToString(crypto.private.Bytes())
	} else {
		return ""
	}

}

func (crypto *Crypto) PublicKeyString() string {

	if crypto != nil && crypto.public != nil {
		return base64.RawStdEncoding.EncodeToString(crypto.public.Bytes())
	} else {
		return ""
	}

}

func (crypto *Crypto) keyWithPeer(peer_public string) ([]byte, error) {

	if crypto != nil && crypto.private != nil {

		peer_bytes, err0 := base64.RawStdEncoding.DecodeString(peer_public)

		if err0 == nil {

			peer_key, err1 := ecdh.X25519().NewPublicKey(peer_bytes)

			if err1 == nil {

				secret, err2 := crypto.private.ECDH(peer_key)

				if err2 == nil {

					hash := sha256.New()
					hash.Write([]byte("exocomp-c2-v1"))
					hash.Write(secret)
					return hash.Sum(nil), nil

				} else {
					return nil, fmt.Errorf("protocol.Crypto: Key agreement failed.")
				}

			} else {
				return nil, fmt.Errorf("protocol.Crypto: Invalid peer public key.")
			}

		} else {
			return nil, fmt.Errorf("protocol.Crypto: Invalid peer public key encoding.")
		}

	} else {
		return nil, fmt.Errorf("protocol.Crypto: Missing key material.")
	}

}

func (crypto *Crypto) Seal(plaintext []byte, peer_public string) (Envelope, error) {

	key, err0 := crypto.keyWithPeer(peer_public)

	if err0 == nil {

		block, err1 := aes.NewCipher(key)

		if err1 == nil {

			aead, err2 := cipher.NewGCM(block)

			if err2 == nil {

				nonce := make([]byte, aead.NonceSize())
				_, err3 := rand.Read(nonce)

				if err3 == nil {

					ciphertext := aead.Seal(nil, nonce, plaintext, nil)

					return Envelope{
						Version:   1,
						PublicKey: crypto.PublicKeyString(),
						Nonce:     base64.RawStdEncoding.EncodeToString(nonce),
						Payload:   base64.RawStdEncoding.EncodeToString(ciphertext),
					}, nil

				} else {
					return Envelope{}, fmt.Errorf("protocol.Crypto: Cannot generate nonce.")
				}

			} else {
				return Envelope{}, fmt.Errorf("protocol.Crypto: Cannot initialize cipher.")
			}

		} else {
			return Envelope{}, fmt.Errorf("protocol.Crypto: Cannot initialize cipher.")
		}

	} else {
		return Envelope{}, err0
	}

}

func (crypto *Crypto) Open(envelope Envelope) ([]byte, error) {

	if envelope.Version == 1 {

		key, err0 := crypto.keyWithPeer(envelope.PublicKey)

		if err0 == nil {

			nonce, err1 := base64.RawStdEncoding.DecodeString(envelope.Nonce)

			if err1 == nil {

				ciphertext, err2 := base64.RawStdEncoding.DecodeString(envelope.Payload)

				if err2 == nil {

					block, err3 := aes.NewCipher(key)

					if err3 == nil {

						aead, err4 := cipher.NewGCM(block)

						if err4 == nil {

							plaintext, err5 := aead.Open(nil, nonce, ciphertext, nil)

							if err5 == nil {
								return plaintext, nil
							} else {
								return nil, fmt.Errorf("protocol.Crypto: Cannot decrypt payload.")
							}

						} else {
							return nil, fmt.Errorf("protocol.Crypto: Cannot initialize cipher.")
						}

					} else {
						return nil, fmt.Errorf("protocol.Crypto: Cannot initialize cipher.")
					}

				} else {
					return nil, fmt.Errorf("protocol.Crypto: Invalid payload encoding.")
				}

			} else {
				return nil, fmt.Errorf("protocol.Crypto: Invalid nonce encoding.")
			}

		} else {
			return nil, err0
		}

	} else {
		return nil, fmt.Errorf("protocol.Crypto: Unsupported envelope version.")
	}

}
