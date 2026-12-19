package c2

import "exocomp/schemas"
import "exocomp/types"
import utils_c2_protocol "exocomp/utils/c2/protocol"
import utils_fs "exocomp/utils/fs"
import "crypto/ecdsa"
import "crypto/elliptic"
import "crypto/rand"
import "crypto/tls"
import "crypto/x509"
import "crypto/x509/pkix"
import "encoding/hex"
import "encoding/json"
import "encoding/pem"
import "fmt"
import "math/big"
import "net"
import "os"
import "path/filepath"
import "time"

type Store struct {
	Playground string
}

func NewStore(playground string) *Store {

	return &Store{
		Playground: playground,
	}

}

func (store *Store) RootDir() string {
	return filepath.Join(store.Playground, ".exocomp", "c2")
}

func (store *Store) AdminDir() string {
	return filepath.Join(store.RootDir(), "admin")
}

func (store *Store) EnsureDirectories() error {

	dirs := []string{
		store.RootDir(),
		store.AdminDir(),
		filepath.Join(store.RootDir(), "acme"),
		filepath.Join(store.RootDir(), "templates"),
	}

	for _, dir := range dirs {

		err := os.MkdirAll(dir, 0700)

		if err != nil {
			return fmt.Errorf("c2.Store.EnsureDirectories: Cannot create state directory.")
		}

	}

	_ = os.Chmod(store.RootDir(), 0700)
	_ = os.Chmod(store.AdminDir(), 0700)
	return nil

}

func (store *Store) DefaultState() types.C2State {

	return types.C2State{
		Implants:    make(map[string]types.C2Implant),
		Tasks:       make(map[string]types.C2Task),
		Listeners:   make(map[string]types.C2Listener),
		Persistence: make(map[string]types.C2PersistenceEntry),
		Audit:       make([]types.C2AuditEvent, 0),
	}

}

func (store *Store) LoadState() (types.C2State, error) {

	state := store.DefaultState()
	path := filepath.Join(store.RootDir(), "state.json")
	buffer, err0 := os.ReadFile(path)

	if err0 == nil {

		err1 := json.Unmarshal(buffer, &state)

		if err1 == nil {

			if state.Implants == nil {
				state.Implants = make(map[string]types.C2Implant)
			}

			if state.Tasks == nil {
				state.Tasks = make(map[string]types.C2Task)
			}

			if state.Listeners == nil {
				state.Listeners = make(map[string]types.C2Listener)
			}

			if state.Persistence == nil {
				state.Persistence = make(map[string]types.C2PersistenceEntry)
			}

			if state.Audit == nil {
				state.Audit = make([]types.C2AuditEvent, 0)
			}

			return state, nil

		} else {
			return state, fmt.Errorf("c2.Store.LoadState: Cannot parse state.")
		}

	} else if os.IsNotExist(err0) == true {
		return state, nil
	} else {
		return state, fmt.Errorf("c2.Store.LoadState: Cannot read state.")
	}

}

func (store *Store) SaveState(state types.C2State) error {

	buffer, err0 := json.MarshalIndent(state, "", "\t")

	if err0 == nil {

		path := filepath.Join(store.RootDir(), "state.json")
		err1 := utils_fs.WriteFileAtomic(path, buffer, 0600)

		if err1 == nil {
			return nil
		} else {
			return fmt.Errorf("c2.Store.SaveState: Cannot write state.")
		}

	} else {
		return fmt.Errorf("c2.Store.SaveState: Cannot serialize state.")
	}

}

func (store *Store) LoadSecrets() (map[string]types.C2ImplantSecret, error) {

	result := make(map[string]types.C2ImplantSecret)
	path := filepath.Join(store.RootDir(), "secrets.json")
	buffer, err0 := os.ReadFile(path)

	if err0 == nil {

		err1 := json.Unmarshal(buffer, &result)

		if err1 == nil {
			return result, nil
		} else {
			return result, fmt.Errorf("c2.Store.LoadSecrets: Cannot parse secrets.")
		}

	} else if os.IsNotExist(err0) == true {
		return result, nil
	} else {
		return result, fmt.Errorf("c2.Store.LoadSecrets: Cannot read secrets.")
	}

}

func (store *Store) SaveSecrets(secrets map[string]types.C2ImplantSecret) error {

	buffer, err0 := json.MarshalIndent(secrets, "", "\t")

	if err0 == nil {

		path := filepath.Join(store.RootDir(), "secrets.json")
		err1 := utils_fs.WriteFileAtomic(path, buffer, 0600)

		if err1 == nil {
			return nil
		} else {
			return fmt.Errorf("c2.Store.SaveSecrets: Cannot write secrets.")
		}

	} else {
		return fmt.Errorf("c2.Store.SaveSecrets: Cannot serialize secrets.")
	}

}

func (store *Store) EnsureServerCrypto() (*utils_c2_protocol.Crypto, error) {

	path := filepath.Join(store.RootDir(), "server.key")
	buffer, err0 := os.ReadFile(path)

	if err0 == nil {

		encoded := string(buffer)
		crypto, err1 := utils_c2_protocol.CryptoFromPrivateKey(encoded)

		if err1 == nil {
			return crypto, nil
		} else {
			return nil, fmt.Errorf("c2.Store.EnsureServerCrypto: Invalid server key.")
		}

	} else if os.IsNotExist(err0) == true {

		crypto, err1 := utils_c2_protocol.NewCrypto()

		if err1 == nil {

			err2 := utils_fs.WriteFileAtomic(path, []byte(crypto.PrivateKeyString()), 0600)

			if err2 == nil {
				return crypto, nil
			} else {
				return nil, fmt.Errorf("c2.Store.EnsureServerCrypto: Cannot persist server key.")
			}

		} else {
			return nil, err1
		}

	} else {
		return nil, fmt.Errorf("c2.Store.EnsureServerCrypto: Cannot read server key.")
	}

}

func (store *Store) EnsureAdminToken() (string, error) {

	path := filepath.Join(store.AdminDir(), "token")
	buffer, err0 := os.ReadFile(path)

	if err0 == nil && len(buffer) > 0 {
		return string(buffer), nil
	} else {

		random := make([]byte, 32)
		_, err1 := rand.Read(random)

		if err1 == nil {

			token := hex.EncodeToString(random)
			err2 := utils_fs.WriteFileAtomic(path, []byte(token), 0600)

			if err2 == nil {
				return token, nil
			} else {
				return "", fmt.Errorf("c2.Store.EnsureAdminToken: Cannot persist admin token.")
			}

		} else {
			return "", fmt.Errorf("c2.Store.EnsureAdminToken: Cannot generate admin token.")
		}

	}

}

func (store *Store) EnsureAdminCert() (tls.Certificate, error) {

	cert_path := filepath.Join(store.AdminDir(), "server.crt")
	key_path := filepath.Join(store.AdminDir(), "server.pem")

	if _, err0 := os.Stat(cert_path); err0 == nil {

		certificate, err1 := tls.LoadX509KeyPair(cert_path, key_path)

		if err1 == nil {
			return certificate, nil
		} else {
			return tls.Certificate{}, fmt.Errorf("c2.Store.EnsureAdminCert: Cannot load admin certificate.")
		}

	} else {

		cert_pem, key_pem, err1 := store.generateCertificate("exocomp-c2d-admin", []string{"localhost", "127.0.0.1"})

		if err1 == nil {

			err2 := utils_fs.WriteFileAtomic(cert_path, cert_pem, 0600)
			err3 := utils_fs.WriteFileAtomic(key_path, key_pem, 0600)

			if err2 == nil && err3 == nil {

				certificate, err4 := tls.X509KeyPair(cert_pem, key_pem)

				if err4 == nil {
					return certificate, nil
				} else {
					return tls.Certificate{}, fmt.Errorf("c2.Store.EnsureAdminCert: Cannot parse admin certificate.")
				}

			} else {
				return tls.Certificate{}, fmt.Errorf("c2.Store.EnsureAdminCert: Cannot persist admin certificate.")
			}

		} else {
			return tls.Certificate{}, err1
		}

	}

}

func (store *Store) generateCertificate(common_name string, dns_names []string) ([]byte, []byte, error) {

	private, err0 := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)

	if err0 == nil {

		serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
		now := time.Now()
		template := x509.Certificate{
			SerialNumber:          serial,
			Subject:               pkix.Name{CommonName: common_name},
			NotBefore:             now.Add(-time.Hour),
			NotAfter:              now.Add(365 * 24 * time.Hour),
			KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment | x509.KeyUsageCertSign,
			ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
			BasicConstraintsValid: true,
			IsCA:                  true,
			DNSNames:              dns_names,
			IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
		}

		der, err1 := x509.CreateCertificate(rand.Reader, &template, &template, &private.PublicKey, private)

		if err1 == nil {

			key_der, err2 := x509.MarshalECPrivateKey(private)

			if err2 == nil {

				cert_pem := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
				key_pem := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: key_der})
				return cert_pem, key_pem, nil

			} else {
				return nil, nil, fmt.Errorf("c2.Store.GenerateCertificate: Cannot encode key.")
			}

		} else {
			return nil, nil, fmt.Errorf("c2.Store.GenerateCertificate: Cannot create certificate.")
		}

	} else {
		return nil, nil, fmt.Errorf("c2.Store.GenerateCertificate: Cannot generate key.")
	}

}

func (store *Store) EnsureClientCA() ([]byte, error) {

	cert_path := filepath.Join(store.RootDir(), "ca.crt")
	key_path := filepath.Join(store.RootDir(), "ca.pem")

	if buffer, err0 := os.ReadFile(cert_path); err0 == nil {
		return buffer, nil
	} else {

		buffer, key_pem, err1 := store.generateCertificate("exocomp-c2-implant-ca", []string{})

		if err1 == nil {

			err2 := utils_fs.WriteFileAtomic(cert_path, buffer, 0600)
			err3 := utils_fs.WriteFileAtomic(key_path, key_pem, 0600)

			if err2 == nil && err3 == nil {
				return buffer, nil
			} else {
				return nil, fmt.Errorf("c2.Store.EnsureClientCA: Cannot persist CA.")
			}

		} else {
			return nil, err1
		}

	}

}

func (store *Store) SignClientCert(common_name string) (string, string, string, error) {

	ca_cert_pem, err0 := store.EnsureClientCA()

	if err0 == nil {

		key_path := filepath.Join(store.RootDir(), "ca.pem")
		key_pem, err1 := os.ReadFile(key_path)

		if err1 == nil {

			ca_block, _ := pem.Decode(ca_cert_pem)
			key_block, _ := pem.Decode(key_pem)

			if ca_block != nil && key_block != nil {

				ca_cert, err2 := x509.ParseCertificate(ca_block.Bytes)
				ca_key, err3 := x509.ParseECPrivateKey(key_block.Bytes)

				if err2 == nil && err3 == nil {

					private, err4 := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)

					if err4 == nil {

						serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
						template := x509.Certificate{
							SerialNumber: serial,
							Subject:      pkix.Name{CommonName: common_name},
							NotBefore:    time.Now().Add(-time.Hour),
							NotAfter:     time.Now().Add(365 * 24 * time.Hour),
							KeyUsage:     x509.KeyUsageDigitalSignature,
							ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
						}

						der, err5 := x509.CreateCertificate(rand.Reader, &template, ca_cert, &private.PublicKey, ca_key)

						if err5 == nil {

							key_der, err6 := x509.MarshalECPrivateKey(private)

							if err6 == nil {

								cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
								key := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: key_der})
								return string(cert), string(key), string(ca_cert_pem), nil

							} else {
								return "", "", "", fmt.Errorf("c2.Store.SignClientCert: Cannot encode client key.")
							}

						} else {
							return "", "", "", fmt.Errorf("c2.Store.SignClientCert: Cannot create client certificate.")
						}

					} else {
						return "", "", "", fmt.Errorf("c2.Store.SignClientCert: Cannot generate client key.")
					}

				} else {
					return "", "", "", fmt.Errorf("c2.Store.SignClientCert: Cannot parse CA material.")
				}

			} else {
				return "", "", "", fmt.Errorf("c2.Store.SignClientCert: Cannot decode CA material.")
			}

		} else {
			return "", "", "", fmt.Errorf("c2.Store.SignClientCert: Cannot read CA key.")
		}

	} else {
		return "", "", "", err0
	}

}

func (store *Store) EnsureListenerCert(listener_id string, domain string) ([]byte, []byte, error) {

	dir := filepath.Join(store.RootDir(), "listeners")
	_ = os.MkdirAll(dir, 0700)
	cert_path := filepath.Join(dir, listener_id+".crt")
	key_path := filepath.Join(dir, listener_id+".key")

	if cert_pem, err0 := os.ReadFile(cert_path); err0 == nil {

		if key_pem, err1 := os.ReadFile(key_path); err1 == nil {
			return cert_pem, key_pem, nil
		}

	}

	names := []string{"localhost", "127.0.0.1"}

	if domain != "" {
		names = append(names, domain)
	}

	cert_pem, key_pem, err2 := store.generateCertificate("exocomp-c2-listener-"+listener_id, names)

	if err2 == nil {

		err3 := utils_fs.WriteFileAtomic(cert_path, cert_pem, 0600)
		err4 := utils_fs.WriteFileAtomic(key_path, key_pem, 0600)

		if err3 == nil && err4 == nil {
			return cert_pem, key_pem, nil
		} else {
			return nil, nil, fmt.Errorf("c2.Store.EnsureListenerCert: Cannot persist listener certificate.")
		}

	} else {
		return nil, nil, err2
	}

}

func (store *Store) ACMECacheDir() string {
	return filepath.Join(store.RootDir(), "acme")
}

func (store *Store) NewAuditEvent(agent string, asset_id string, implant_id string, method string, outcome string, detail string) types.C2AuditEvent {
	return types.C2AuditEvent{
		ID:        NewID("evt"),
		Time:      schemas.NewDatetime(),
		Agent:     agent,
		AssetID:   asset_id,
		ImplantID: implant_id,
		Method:    method,
		Outcome:   outcome,
		Detail:    detail,
	}
}

func (store *Store) ReadAdminURL() (string, error) {

	buffer, err0 := os.ReadFile(filepath.Join(store.AdminDir(), "url"))

	if err0 == nil && len(buffer) > 0 {
		return string(buffer), nil
	} else {
		return "", fmt.Errorf("c2.Store.ReadAdminURL: Admin URL is not available.")
	}

}

func (store *Store) WriteAdminURL(url string) error {

	err := utils_fs.WriteFileAtomic(filepath.Join(store.AdminDir(), "url"), []byte(url), 0600)

	if err == nil {
		return nil
	} else {
		return fmt.Errorf("c2.Store.WriteAdminURL: Cannot write admin URL.")
	}

}
