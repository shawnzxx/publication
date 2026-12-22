package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// users maps a user ID to its "can create link" permission; unknown users get a 404.
// The Pact provider verification mutates it through provider state handlers.
var (
	usersMu sync.RWMutex
	users   = map[string]bool{"user-with-permission": true}
)

func lookupUser(id string) (canCreate, exists bool) {
	usersMu.RLock()
	defer usersMu.RUnlock()
	canCreate, exists = users[id]
	return canCreate, exists
}

func setUser(id string, canCreate bool) {
	usersMu.Lock()
	defer usersMu.Unlock()
	users[id] = canCreate
}

func deleteUser(id string) {
	usersMu.Lock()
	defer usersMu.Unlock()
	delete(users, id)
}

func main() {
	http.HandleFunc("/users/", permissionsHandler)
	fmt.Println("Dummy User Service 启动于 :8090...")
	http.ListenAndServe(":8090", nil)
}

func permissionsHandler(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "users" || parts[2] != "permissions" {
		http.NotFound(w, r)
		return
	}
	userID := parts[1]

	// 这是一个非常简单的 dummy 逻辑
	// 在 E2E 测试中，我们只需要它能为特定的测试用户返回正确的结果
	canCreate, exists := lookupUser(userID)
	if !exists {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]bool{"can_create": canCreate})
}
