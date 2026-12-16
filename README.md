Run all tests in backend folder and below it: 
```sh
cd backend
go test -v ./...
```
Files with '_test.go' at the end are all test file.

Install and start Dependencies
```sh
cd frontend
yarn
``` 
Start Vite development server
```sh
yarn dev
``` 
Start the database, web-server and proxy
```sh
Docker compose up --build
``` 

Stop the database, web-server and proxy
```sh
Docker compose down
``` 

Mit api.http hast du die Möglichkeit deine API-Routen zu testen und es folgt den Template:
```
Methode URL
Header
(Leerzeile)
Body
```

Die API Routen sind schon definiert und gut dokumentiert in Swagger. 
Die Dokumentation kann mit folgendem Befehl erzeugt werden. 
```sh
go run github.com/swaggo/swag/cmd/swag@latest init --parseInternal
```
Um sich diese ansehen zu können, soll das Backend am laufen sein. Die API Routen sind auf `http://localhost:8080/swagger/index.html` zu finden.  
