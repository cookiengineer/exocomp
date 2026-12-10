package session

import "exocomp/engine"
import "exocomp/ui/web/handlers"
import "encoding/json"
import "net/http"
import "strconv"

func Questions(session *engine.Session, request *http.Request, response http.ResponseWriter) {

	if request.Method == http.MethodGet {

		payload, err0 := json.MarshalIndent(session.GetQuestions(), "", "\t")

		if err0 == nil {

			response.Header().Set("Content-Type", "application/json")
			response.Header().Set("Content-Length", strconv.Itoa(len(payload)))
			response.WriteHeader(http.StatusOK)
			response.Write(payload)

		} else {
			handlers.InternalServerError(session, err0, request, response)
		}

	} else {
		handlers.MethodNotAllowed(session, request, response)
	}

}
