APP_NAME = jombgo
VERSION_FILE = internal/version.go

# Cek file internal/version.go, kalau ada ambil versinya, kalau nggak pakai default
ifeq ("$(wildcard $(VERSION_FILE))","")
VERSION = v0.8
else
VERSION = $(shell grep Version $(VERSION_FILE) | cut -d '"' -f2)
endif

build:
	@echo "==> Building $(APP_NAME) $(VERSION)"
	go build -o $(APP_NAME) main.go
	@echo "[OK] Built ./$(APP_NAME)"

install:
	@echo "==> Installing..."
	go install
	@echo "[OK] Installed to Go bin folder"

clean:
	@echo "==> Cleaning..."
	@if [ -f $(APP_NAME) ]; then rm -f $(APP_NAME); echo "[OK] Removed binary"; else echo "[INFO] No binary found"; fi

help:
	@echo "make build | install | clean"
