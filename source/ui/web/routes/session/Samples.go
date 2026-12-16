package session

import "exocomp/engine"
import "exocomp/tools/samples"
import "exocomp/ui/web/handlers"
import "encoding/json"
import "net/http"
import "strconv"

func Samples(session *engine.Session, request *http.Request, response http.ResponseWriter) {

	if request.Method == http.MethodGet {

		tool := session.GetTool("samples.List")

		if tool != nil {

			samples_tool, ok := tool.(*samples.Samples)

			if ok == true {

				response_payload, err0 := json.MarshalIndent(samples_tool, "", "\t")

				if err0 == nil {

					response.Header().Set("Content-Type", "application/json")
					response.Header().Set("Content-Length", strconv.Itoa(len(response_payload)))
					response.WriteHeader(http.StatusOK)
					response.Write(response_payload)

				} else {
					handlers.InternalServerError(session, err0, request, response)
				}

			} else {
				handlers.NotFound(session, request, response)
			}

		} else {
			handlers.NotFound(session, request, response)
		}

	} else {
		handlers.MethodNotAllowed(session, request, response)
	}

}
