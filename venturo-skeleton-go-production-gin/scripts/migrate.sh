
# Migration script for feature-based migrations
# This script supports both monolith and microservices architecture

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
MIGRATIONS_BASE_DIR="internal/db/migrations"
MIGRATE_CMD="$HOME/go/bin/migrate"

# Source .env file if exists
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Build database URL base (feature-specific table will be appended)
DB_URL_BASE="mysql://${DB_USER}:${DB_PASSWORD}@tcp(${DB_HOST}:${DB_PORT})/${DB_NAME}"

# Function to get feature-specific database URL with custom migration table
get_db_url() {
    local feature=$1
    # Use x-migrations-table parameter to specify custom table name per feature
    echo "${DB_URL_BASE}?x-migrations-table=schema_migrations_${feature}"
}

# Help function
show_help() {
    echo -e "${BLUE}Feature-based Migration Tool${NC}"
    echo ""
    echo "Usage: $0 <command> [feature] [args]"
    echo ""
    echo "Commands:"
    echo "  up [feature]           - Run migrations up (all features or specific feature)"
    echo "  down [feature]         - Run migrations down (all features or specific feature)"
    echo "  create <feature> <name> - Create new migration for feature"
    echo "  version [feature]      - Show migration version"
    echo "  force <feature> <ver>  - Force migration to specific version"
    echo "  list                   - List all features with migrations"
    echo ""
    echo "Examples:"
    echo "  $0 up                          # Run all migrations"
    echo "  $0 up user_management          # Run user_management migrations only"
    echo "  $0 create user_management add_profile_fields"
    echo "  $0 down user_management        # Rollback user_management migrations"
    echo ""
}

# List all features
list_features() {
    echo -e "${BLUE}Available features with migrations:${NC}"
    for feature_dir in "$MIGRATIONS_BASE_DIR"/*; do
        if [ -d "$feature_dir" ]; then
            feature=$(basename "$feature_dir")
            count=$(ls -1 "$feature_dir"/*.up.sql 2>/dev/null | wc -l)
            echo -e "  ${GREEN}$feature${NC} ($count migrations)"
        fi
    done
}

# Get all features in order (alphabetically for now)
get_features() {
    for feature_dir in "$MIGRATIONS_BASE_DIR"/*; do
        if [ -d "$feature_dir" ]; then
            basename "$feature_dir"
        fi
    done | sort
}

# Run migrations up
migrate_up() {
    local feature=$1

    if [ -n "$feature" ]; then
        # Run migration for specific feature
        echo -e "${BLUE}Running migrations UP for feature: ${GREEN}$feature${NC}"
        migration_dir="$MIGRATIONS_BASE_DIR/$feature"

        if [ ! -d "$migration_dir" ]; then
            echo -e "${RED}Error: Feature '$feature' not found${NC}"
            exit 1
        fi

        DB_URL=$(get_db_url "$feature")
        $MIGRATE_CMD -path "$migration_dir" -database "$DB_URL" up
        echo -e "${GREEN}✓ Migrations completed for $feature${NC}"
    else
        # Run migrations for all features
        echo -e "${BLUE}Running migrations UP for all features${NC}"
        for feature in $(get_features); do
            echo -e "\n${YELLOW}→ Feature: $feature${NC}"
            migration_dir="$MIGRATIONS_BASE_DIR/$feature"
            DB_URL=$(get_db_url "$feature")
            $MIGRATE_CMD -path "$migration_dir" -database "$DB_URL" up || true
        done
        echo -e "\n${GREEN}✓ All migrations completed${NC}"
    fi
}

# Run migrations down
migrate_down() {
    local feature=$1

    if [ -n "$feature" ]; then
        # Rollback migration for specific feature
        echo -e "${BLUE}Running migrations DOWN for feature: ${GREEN}$feature${NC}"
        migration_dir="$MIGRATIONS_BASE_DIR/$feature"

        if [ ! -d "$migration_dir" ]; then
            echo -e "${RED}Error: Feature '$feature' not found${NC}"
            exit 1
        fi

        DB_URL=$(get_db_url "$feature")
        $MIGRATE_CMD -path "$migration_dir" -database "$DB_URL" down 1
        echo -e "${GREEN}✓ Rollback completed for $feature${NC}"
    else
        # Rollback migrations for all features (reverse order)
        echo -e "${BLUE}Running migrations DOWN for all features${NC}"
        for feature in $(get_features | tac); do
            echo -e "\n${YELLOW}→ Feature: $feature${NC}"
            migration_dir="$MIGRATIONS_BASE_DIR/$feature"
            DB_URL=$(get_db_url "$feature")
            $MIGRATE_CMD -path "$migration_dir" -database "$DB_URL" down 1 || true
        done
        echo -e "\n${GREEN}✓ All rollbacks completed${NC}"
    fi
}

# Create new migration
create_migration() {
    local feature=$1
    local name=$2

    if [ -z "$feature" ] || [ -z "$name" ]; then
        echo -e "${RED}Error: Feature and migration name required${NC}"
        echo "Usage: $0 create <feature> <migration_name>"
        exit 1
    fi

    migration_dir="$MIGRATIONS_BASE_DIR/$feature"
    mkdir -p "$migration_dir"

    echo -e "${BLUE}Creating migration for feature: ${GREEN}$feature${NC}"
    $MIGRATE_CMD create -ext sql -dir "$migration_dir" "$name"
    echo -e "${GREEN}✓ Migration created in $migration_dir${NC}"
}

# Show migration version
show_version() {
    local feature=$1

    if [ -n "$feature" ]; then
        echo -e "${BLUE}Migration version for feature: ${GREEN}$feature${NC}"
        migration_dir="$MIGRATIONS_BASE_DIR/$feature"

        if [ ! -d "$migration_dir" ]; then
            echo -e "${RED}Error: Feature '$feature' not found${NC}"
            exit 1
        fi

        DB_URL=$(get_db_url "$feature")
        $MIGRATE_CMD -path "$migration_dir" -database "$DB_URL" version
    else
        echo -e "${BLUE}Migration versions for all features:${NC}"
        for feature in $(get_features); do
            echo -e "\n${YELLOW}→ Feature: $feature${NC}"
            migration_dir="$MIGRATIONS_BASE_DIR/$feature"
            DB_URL=$(get_db_url "$feature")
            $MIGRATE_CMD -path "$migration_dir" -database "$DB_URL" version || true
        done
    fi
}

# Force migration version
force_version() {
    local feature=$1
    local version=$2

    if [ -z "$feature" ] || [ -z "$version" ]; then
        echo -e "${RED}Error: Feature and version required${NC}"
        echo "Usage: $0 force <feature> <version>"
        exit 1
    fi

    migration_dir="$MIGRATIONS_BASE_DIR/$feature"

    if [ ! -d "$migration_dir" ]; then
        echo -e "${RED}Error: Feature '$feature' not found${NC}"
        exit 1
    fi

    echo -e "${YELLOW}⚠ Forcing migration version for feature: ${GREEN}$feature${NC} to ${RED}$version${NC}"
    DB_URL=$(get_db_url "$feature")
    $MIGRATE_CMD -path "$migration_dir" -database "$DB_URL" force "$version"
    echo -e "${GREEN}✓ Version forced${NC}"
}

# Main command router
case "$1" in
    up)
        migrate_up "$2"
        ;;
    down)
        migrate_down "$2"
        ;;
    create)
        create_migration "$2" "$3"
        ;;
    version)
        show_version "$2"
        ;;
    force)
        force_version "$2" "$3"
        ;;
    list)
        list_features
        ;;
    help|--help|-h|"")
        show_help
        ;;
    *)
        echo -e "${RED}Unknown command: $1${NC}"
        show_help
        exit 1
        ;;
esac
