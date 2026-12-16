package session

import "exocomp/engine"
import "exocomp/ui/web/handlers"
import "encoding/json"
import "net/http"
import "strconv"

func Compact(session *engine.Session, request *http.Request, response http.ResponseWriter) {

	if request.Method == http.MethodPost {

		err0 := session.Compact()

		if err0 == nil {

			agent := session.GetAgent("")
			payload := map[string]any{
				"compacted": true,
			}

			if agent != nil && agent.Compaction != nil {

				payload["compaction"] = agent.Compaction
				payload["summarized_count"] = agent.Compaction.SummarizedCount
				payload["compactions"] = agent.Compaction.Compactions

			}

			response_payload, err1 := json.MarshalIndent(payload, "", "\t")

			if err1 == nil {

				response.Header().Set("Content-Type", "application/json")
				response.Header().Set("Content-Length", strconv.Itoa(len(response_payload)))
				response.WriteHeader(http.StatusOK)
				response.Write(response_payload)

			} else {
				handlers.InternalServerError(session, err1, request, response)
			}

		} else {
			handlers.BadRequest(session, err0, request, response)
		}

	} else {
		handlers.MethodNotAllowed(session, request, response)
	}

}
