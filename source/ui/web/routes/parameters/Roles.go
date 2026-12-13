package parameters

import "exocomp/engine"
import "exocomp/ui/web/handlers"
import "encoding/json"
import "net/http"
import "sort"
import "strconv"

func Roles(session *engine.Session, request *http.Request, response http.ResponseWriter) {

	if request.Method == http.MethodGet {

		options := make([]string, 0)

		if session.Blueprints != nil {
			options = session.Blueprints.AgentNames()
		}

		sort.Strings(options)

		response_payload, err1 := json.MarshalIndent(options, "", "\t")

		if err1 == nil {

			response.Header().Set("Content-Type", "application/json")
			response.Header().Set("Content-Length", strconv.Itoa(len(response_payload)))
			response.WriteHeader(http.StatusOK)
			response.Write(response_payload)

		} else {
			handlers.InternalServerError(session, err1, request, response)
		}

	} else {
		handlers.MethodNotAllowed(session, request, response)
	}

}
