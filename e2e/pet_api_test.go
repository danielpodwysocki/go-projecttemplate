package e2e

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"
)

func startServer(t *testing.T) (baseURL string, cleanup func()) {
	t.Helper()

	// Find a free port
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("finding free port: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()

	cmd := exec.Command("go", "run", "../cmd/pet-api/")
	cmd.Env = append(os.Environ(), fmt.Sprintf("PORT=%d", port))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		t.Fatalf("starting server: %v", err)
	}

	baseURL = fmt.Sprintf("http://localhost:%d", port)

	// Wait for server to be ready
	waitForReady(t, baseURL+"/healthz", 10*time.Second)

	return baseURL, func() {
		cmd.Process.Signal(os.Interrupt)
		cmd.Wait()
	}
}

func waitForReady(t *testing.T, url string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 1 * time.Second}

	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("server not ready after %s", timeout)
}

func TestHealthz(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()

	resp, err := http.Get(baseURL + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestGetAllPets(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()

	resp, err := http.Get(baseURL + "/pets")
	if err != nil {
		t.Fatalf("GET /pets: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var pets []struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&pets); err != nil {
		t.Fatalf("decoding response: %v", err)
	}

	if len(pets) != 4 {
		t.Errorf("expected 4 pets, got %d", len(pets))
	}

	names := make(map[string]bool)
	for _, p := range pets {
		names[p.Name] = true
	}
	for _, expected := range []string{"Rex", "Buddy", "Whiskers", "Luna"} {
		if !names[expected] {
			t.Errorf("expected pet %q not found", expected)
		}
	}
}

func TestGetPetByName(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()

	resp, err := http.Get(baseURL + "/pets/Rex")
	if err != nil {
		t.Fatalf("GET /pets/Rex: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var pet struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&pet); err != nil {
		t.Fatalf("decoding response: %v", err)
	}

	if pet.Name != "Rex" {
		t.Errorf("expected name Rex, got %s", pet.Name)
	}
	if pet.Age != 3 {
		t.Errorf("expected age 3, got %d", pet.Age)
	}
}

func TestGetPetByNameNotFound(t *testing.T) {
	baseURL, cleanup := startServer(t)
	defer cleanup()

	resp, err := http.Get(baseURL + "/pets/nonexistent")
	if err != nil {
		t.Fatalf("GET /pets/nonexistent: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", resp.StatusCode)
	}
}
