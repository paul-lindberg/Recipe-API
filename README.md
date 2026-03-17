# Recipe API made in GO

This API is for creating recipes.

# Development

## Database Migrations

### Installing golang-migrate CLI

Install the migration CLI tool by following the official installation guide:
https://github.com/golang-migrate/migrate/tree/master/cmd/migrate#installation

**Quick install options:**

**macOS (Homebrew):**
```bash
brew install golang-migrate
```

**Windows (Scoop):**
```bash
scoop install migrate
```

**Linux/macOS (curl):**
```bash
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/
```

**Go install:**
```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### Creating a New Migration

When you need to modify the database schema:

1. **Create migration files using the CLI:**
   ```bash
   migrate create -ext sql -dir db/migrationFiles -seq your_migration_name
   ```

   Example:
   ```bash
   migrate create -ext sql -dir db/migrationFiles -seq create_recipes_table
   ```

2. **This creates two files:**
   - `000001_your_migration_name.up.sql` - Contains the changes to apply
   - `000001_your_migration_name.down.sql` - Contains how to rollback those changes

3. **Write your SQL in the `up` file:**
   ```sql
   CREATE TABLE IF NOT EXISTS recipes (
       id SERIAL PRIMARY KEY,
       title VARCHAR(255) NOT NULL,
       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
   );
   ```

4. **Write the rollback SQL in the `down` file:**
   ```sql
   DROP TABLE IF EXISTS recipes;
   ```

5. **Run the migration** - Your application will automatically run pending migrations on startup via the `database.go` initialization code.

### Best Practices

- Always include `IF NOT EXISTS` for CREATE statements
- Always include `IF EXISTS` for DROP statements
- Keep migrations focused - one logical change per migration
- Test your down migrations to ensure they work
- Never edit existing migration files that have been run in production
- Commit both `.up.sql` and `.down.sql` files to version control

### Database Workflow: Migrations Control Schema

**Core Rule: Use migrations for schema changes, DBeaver for everything else**

**Use DBeaver for:**
- Viewing data
- Running queries
- Debugging
- Manual data entry

**Use migration files for:**
- CREATE TABLE
- ALTER TABLE
- DROP TABLE/COLUMN
- Any schema changes

**Workflow to Prevent Schema Drift:**

1. Want to add a column? → Write a migration file first
2. Run `migrate up` (or start your app)
3. Now you see it in DBeaver

**ADHD-Friendly Rule:**
> "If I'm tempted to click 'Add Column' in DBeaver, write it in a migration file instead"

**If You've Already Made Changes in DBeaver:**

Check what your current schema looks like using PostgreSQL's information schema:

```sql
-- See all tables
SELECT table_name FROM information_schema.tables
WHERE table_schema = 'public';

-- See columns in a table
SELECT column_name, data_type, is_nullable
FROM information_schema.columns
WHERE table_name = 'recipes';
```

Or use DBeaver's built-in tools:
- Right-click database → "Generate SQL" → "DDL"
- This shows you CREATE TABLE statements for your current schema
- Compare this to what your migrations would create