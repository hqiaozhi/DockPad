format:
	cd web && npm run format

dist: format
	cd web && npm run build

copy: dist
	cp -r web/dist ./server/resource/public/html/


pack: copy
	cd server && gf pack resource/public/html/dist internal/packed/data.go -n packed -y

build: pack
	cd server && make build-all