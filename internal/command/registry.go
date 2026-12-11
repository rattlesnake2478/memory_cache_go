package command

import (
	"fmt"
	"strings"

	"github.com/rattlesnake2478/memory_cache_go/internal/protocol/resp2"
	"github.com/rattlesnake2478/memory_cache_go/internal/storage"
)

// Handler executes a single command. args excludes the command name itself.
// Returns a RESP value — either a result or a RESP error (never a Go error;
// transport-level errors are the server's concern).
type Handler func(args [][]byte) resp2.Value

// Registry maps command names (case-insensitive) to handlers.
type Registry struct {
	handlers map[string]Handler
}

// New wires all known commands to the given storage engine.
func New(e storage.Engine) *Registry {
	registry := Registry{
		handlers: make(map[string]Handler),
	}

	registry.handlers["GET"] = handleGet(e)
	registry.handlers["SET"] = handleSet(e)
	registry.handlers["DEL"] = handleDel(e)
	registry.handlers["EXPIRE"] = handleExpire(e)
	registry.handlers["EXISTS"] = handleExists(e)
	registry.handlers["PERSIST"] = handlePersist(e)
	registry.handlers["TTL"] = handleTTL(e)
	registry.handlers["KEYS"] = handleKeys(e)

	return &registry
}

// Dispatch looks up cmd case-insensitively and invokes its handler.
// Unknown commands and wrong argument counts produce RESP errors.
func (r *Registry) Dispatch(cmd string, args [][]byte) resp2.Value {
	cmdU := strings.ToUpper(cmd)
	handler, ok := r.handlers[cmdU]
	if !ok {
		return resp2.Error(fmt.Sprintf("ERR unknown command '%s'", cmd))
	}
	return handler(args)
}
