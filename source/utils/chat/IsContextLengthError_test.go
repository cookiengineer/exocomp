package chat

import "net/http"
import "testing"

func TestIsContextLengthErrorClassifiesProviderResponses(t *testing.T) {

	if IsContextLengthError(http.StatusBadRequest, []byte(`{"error":{"code":"context_length_exceeded","message":"maximum context length is 128000"}}`)) == false {
		t.Errorf("Expected context length error")
	}

	if IsContextLengthError(413, []byte("payload too large")) == false {
		t.Errorf("Expected payload too large error")
	}

	if IsContextLengthError(http.StatusBadRequest, []byte(`{"error":{"message":"invalid tool schema"}}`)) == true {
		t.Errorf("Expected unrelated bad request not to be classified as context error")
	}

	if IsContextLengthError(http.StatusInternalServerError, []byte("context length exceeded")) == true {
		t.Errorf("Expected server error not to be classified without status match")
	}

}
