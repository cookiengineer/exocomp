package session

import "exocomp/engine"
import "exocomp/ui/web/handlers"
import "encoding/json"
import "fmt"
import "io"
import "net/http"

type answerRequest struct {
	ID     string `json:"id"`
	Answer string `json:"answer"`
}

func Answer(session *engine.Session, request *http.Request, response http.ResponseWriter) {

	if request.Method == http.MethodPost {

		if request.Header.Get("Content-Type") == "application/json" {

			payload, err0 := io.ReadAll(request.Body)

			if err0 == nil {

				body := answerRequest{}
				err1 := json.Unmarshal(payload, &body)

				if err1 == nil && body.ID != "" {

					err2 := session.AnswerQuestion(body.ID, body.Answer)

					if err2 == nil {

						response.Header().Set("Content-Type", "application/json")
						response.WriteHeader(http.StatusOK)
						response.Write([]byte(`{"ok":true}`))

					} else {
						handlers.BadRequest(session, err2, request, response)
					}

				} else {
					handlers.BadRequest(session, fmt.Errorf("Invalid answer payload."), request, response)
				}

			} else {
				handlers.BadRequest(session, err0, request, response)
			}

		} else {
			handlers.UnsupportedMediaType(session, request, response)
		}

	} else {
		handlers.MethodNotAllowed(session, request, response)
	}

}
