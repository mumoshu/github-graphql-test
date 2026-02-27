REPO_OWNER ?= helmfile
REPO_NAME ?= helmfile
export REPO_OWNER REPO_NAME

.PHONY: all no-orderby orderby-desc orderby-asc orderby-no-direction

all: no-orderby orderby-desc orderby-asc orderby-no-direction

no-orderby:
	@echo "========================================"
	@echo "  WITHOUT orderBy (default ordering)"
	@echo "========================================"
	@go run ./cmd/no-orderby
	@echo ""

orderby-desc:
	@echo "========================================"
	@echo "  orderBy TAG_COMMIT_DATE DESC"
	@echo "  (most recent first)"
	@echo "========================================"
	@go run ./cmd/orderby-desc
	@echo ""

orderby-asc:
	@echo "========================================"
	@echo "  orderBy TAG_COMMIT_DATE ASC"
	@echo "  (oldest first)"
	@echo "========================================"
	@go run ./cmd/orderby-asc
	@echo ""

orderby-no-direction:
	@echo "========================================"
	@echo "  orderBy TAG_COMMIT_DATE (no direction)"
	@echo "  (direction omitted — expects error)"
	@echo "========================================"
	@-go run ./cmd/orderby-no-direction
	@echo ""
