package session

import "exocomp/engine"
import tools_c2 "exocomp/tools/c2"
import "exocomp/ui/web/handlers"
import "encoding/json"
import "net/http"
import "strconv"

func C2(session *engine.Session, request *http.Request, response http.ResponseWriter) {

	if request.Method == http.MethodGet {

		tool := session.GetTool("c2.Status")

		if tool == nil {
			tool = session.GetTool("c2.ListImplants")
		}

		if tool != nil {

			c2_tool, ok := tool.(*tools_c2.C2)

			if ok == true {

				snapshot, err0 := c2_tool.Snapshot()

				if err0 == nil {

					response_payload, err1 := json.MarshalIndent(snapshot, "", "\t")

					if err1 == nil {

						response.Header().Set("Content-Type", "application/json")
						response.Header().Set("Content-Length", strconv.Itoa(len(response_payload)))
						response.WriteHeader(http.StatusOK)
						response.Write(response_payload)

					} else {
						handlers.InternalServerError(session, err1, request, response)
					}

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
