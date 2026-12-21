.PHONY: all backend frontend

all: backend frontend

backend:
	cd backend/ && go build
	scp backend/backend tulkun:~/git/recipe_planning/

frontend:
	yarn run build
	rsync -r --progress build tulkun:~/git/recipe_planning
