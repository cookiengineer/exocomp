package c2

import "exocomp/types"
import utils_c2_protocol "exocomp/utils/c2/protocol"
import "encoding/json"
import "testing"

func TestServer_ImplantPollAndTask(t *testing.T) {

	playground := t.TempDir()
	server, err0 := NewServer(playground)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, err0.Error())
	}

	listener, err1 := server.StartListener(types.C2Listener{
		Transport: "https",
		Bind:      "127.0.0.1",
		Port:      0,
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err1, err1.Error())
	}

	defer server.Stop()

	created, err2 := server.CreateImplantFromMap(map[string]any{
		"asset_id":     "ast_12345678",
		"listener_id":  listener.ID,
		"name":         "test",
		"label":        "label",
		"install_path": "/tmp/implant",
	})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err2, err2.Error())
	}

	implant_value := created["implant"].(types.C2Implant)
	spec := created["spec"].(types.C2BuildSpec)

	if spec.ServerCert == "" || spec.ServerPublicKey == "" || spec.Token == "" {
		t.Fatalf("Expected complete build spec, got %+v", spec)
	}

	poll := func(message map[string]any) map[string]any {

		crypto, err := utils_c2_protocol.NewCrypto()

		if err != nil {
			t.Fatalf("Expected %v to be nil", err)
		}

		plaintext, _ := json.Marshal(message)
		envelope, err := crypto.Seal(plaintext, spec.ServerPublicKey)

		if err != nil {
			t.Fatalf("Expected %v to be nil, got %s", err, err.Error())
		}

		body, _ := json.Marshal(envelope)
		response_envelope, err := server.handleImplantBytes(listener.ID, body)

		if err != nil {
			t.Fatalf("Expected %v to be nil, got %s", err, err.Error())
		}

		decrypted, err := crypto.Open(response_envelope)

		if err != nil {
			t.Fatalf("Expected %v to be nil, got %s", err, err.Error())
		}

		result := make(map[string]any)
		_ = json.Unmarshal(decrypted, &result)
		return result

	}

	poll(map[string]any{"type": "poll", "implant_id": implant_value.ID, "token": spec.Token, "hostname": "target"})
	implants := server.ListImplants()

	if len(implants) != 1 || implants[0].Status != "active" {
		t.Fatalf("Expected active implant, got %+v", implants)
	}

	task, err3 := server.CreateTaskFromMap(map[string]any{
		"implant_id":   implant_value.ID,
		"method":       "exec",
		"arguments":    map[string]any{"command": "id"},
		"requested_by": "tester",
	})

	if err3 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err3, err3.Error())
	}

	response := poll(map[string]any{"type": "poll", "implant_id": implant_value.ID, "token": spec.Token})
	tasks, _ := response["tasks"].([]any)

	if len(tasks) != 1 {
		t.Fatalf("Expected one dispatched task, got %+v", response)
	}

	poll(map[string]any{
		"type":       "poll",
		"implant_id": implant_value.ID,
		"token":      spec.Token,
		"results":    []map[string]any{{"id": task.ID, "status": "done", "result": "ok"}},
	})

	finished, err4 := server.GetTaskFromMap(map[string]any{"id": task.ID})

	if err4 != nil || finished.Status != "done" || finished.Result != "ok" {
		t.Fatalf("Expected finished task, got %+v err=%v", finished, err4)
	}

	_, err5 := server.handleImplantBytes(listener.ID, mustEnvelope(t, map[string]any{
		"type": "poll", "implant_id": implant_value.ID, "token": "wrong",
	}, spec.ServerPublicKey))

	if err5 == nil {
		t.Fatalf("Expected invalid token to fail")
	}

}

func mustEnvelope(t *testing.T, message map[string]any, server_key string) []byte {

	t.Helper()
	crypto, err0 := utils_c2_protocol.NewCrypto()

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	plaintext, _ := json.Marshal(message)
	envelope, err1 := crypto.Seal(plaintext, server_key)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	body, _ := json.Marshal(envelope)
	return body

}
