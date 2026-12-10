# GoTasks
GoTasks is a simple RESTful application for data storing and notetaking.
## Features
- **CRUD Workflow**: implements the 4 CRUD methods (create, read, update, delete)
- **Base de datos**: SQLite for data storage
- **Tests**: build following TDD workflows
## Install
### Requirements
- **Go**: 1.24.4
- **SQLite3**: 3.46.1
### Install from source
```bash
git clone https://github.com/JD1705/gotasks.git
cd gotasks
go build
```
### Configuration
configure the env variables
```.env
# sqlite file
DB_PATH=notes.db

# server port
PORT=5000
```
or copy the `.env.example` content into the `.env` file
## Usage
```bash
# run the binary after building (see `install from source`) to start the server
./gotasks # in root directory

# Request Example
curl -X POST http://localhost:8000/note/write \
  -H "Content-Type: application/json" \
  -d '{"title": "Buy Groceries", "description": "remember to buy groceries"}'
```
## API Endpoints

| Method | Endpoint       | Description             |
| ------ | -------------- | ----------------------- |
| POST   | `/note/write`  | Write a note            |
| GET    | `/note/read/<id>`   | Read an existing note   |
| PUT    | `/note/update/<id>` | Update an existing note |
| DELETE | `/note/delete/<id>` | Delete an existing note |
## Structure
```text
.
├── .env.example
├── database.go
├── getenv.go
├── go.mod
├── go.sum
├── LICENSE
├── logger.go
├── main.go
├── README.md
├── server.go
└── server_test.go
```
## Testing
```bash
# use this in the root directory
go test
```
## License
This project is under the MIT license. For more information read [License](LICENSE)
