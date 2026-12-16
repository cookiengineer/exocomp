package engine

import "exocomp/blueprints"
import "exocomp/types"
import utils_chat "exocomp/utils/chat"
import utils_compaction "exocomp/utils/compaction"
import net_http "net/http"
import "path/filepath"
import "sync"

func RestoreSession(playground string, backup Session, config *types.Config) *Session {

	client := &net_http.Client{
		Timeout: utils_chat.RetryRequestTimeout,
	}

	session := &Session{
		Agent:    backup.Agent,
		Config:   config,
		Console:  types.NewConsole(nil, nil, 0),
		Recovery: NewRecovery(playground),
		Waiting:  false,
		client:   client,
		mutex:    &sync.RWMutex{},
		adapters: make(map[string]types.Adapter),
		tools:    make(map[string]types.Tool),
		changes:  make(chan struct{}, 1),
	}

	if backup.Console != nil {
		session.Console.Messages = backup.Console.Messages
	}

	if session.Config == nil && backup.Config != nil {
		session.Config = backup.Config
	}

	if session.Config != nil && backup.Config != nil {

		// NOTE: Current runtime configuration is authoritative. The backup
		// contributes history and agents, never stale URLs, providers or
		// coordinator settings. If no current config was supplied, keep the
		// legacy fallback above and re-anchor its paths below.

		if session.Config == backup.Config && backup.Config.Playground == backup.Config.Sandbox {

			session.Config.Playground = playground
			session.Config.Sandbox = playground

		} else if session.Config == backup.Config {

			relative_sandbox, err3 := filepath.Rel(backup.Config.Playground, backup.Config.Sandbox)

			if err3 == nil {

				session.Config.Playground = playground
				session.Config.Sandbox = filepath.Join(playground, relative_sandbox)

			}

		}

	}

	if session.Agent != nil && session.Config != nil {
		session.Agent.Sandbox = session.Config.Sandbox
	}

	if session.Config != nil {

		store, _ := blueprints.NewStore(session.Config.Playground)
		session.Blueprints = store

	}

	if session.Agent != nil {

		for m, message := range session.Agent.Messages {
			session.Agent.Messages[m] = session.normalizeMessage(message)
		}

		if session.Agent.Compaction != nil {

			non_system := utils_compaction.NonSystemMessages(session.Agent.Messages)

			if session.Agent.Compaction.SummarizedCount < 0 {
				session.Agent.Compaction.SummarizedCount = 0
			}

			if session.Agent.Compaction.SummarizedCount > len(non_system) {
				session.Agent.Compaction.SummarizedCount = len(non_system)
			}

		}

		if session.Config != nil {

			if provider, ok := session.Config.Providers[session.Agent.Model]; ok == true && provider.ContextLength > 0 {
				session.Agent.ContextUsage.Length = int(provider.ContextLength)
			}

		}

	}

	return session

}
