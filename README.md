# backend

## Environment Variables
```env
DATA_DIR=<dir> # Directory to store data (sqlite db and uploads)
FRONTEND_URL=<url to frontend>
BACKEND_URL=<url of the application>
DEFAULT_REDIRECT=<url to redirect to upon login>
TEST_MODE=true # used for running the tests via bruno
MAGIC_KEY_API_KEY=<key> # for creating magic link users
MAGIC_KEY_NO_LOGIN=true # if you want to disable magic key creation requiring main login
```

## Development
> [!IMPORTANT]
> To push any changes to this repo, all your commits must be signed.
> If you are getting errors related to that, please ensure that you have enabled code signing in git and have uploaded your public key to GitHub.

### API docs
API documentation is available at `<url>/swagger/index.html`, for local development typically at [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

### Starting for backend development
```bash
./launch.sh
```
This will run it in development mode with a sqlite backend. Setting env vars will override the config file settings

### Running tests
Run the provided script in the `testing` directory after spinning up the backend using
```bash
./launch.sh testing
```
This will start the backend in testing mode (i.e. with some extra routes to facilitate the tests, such as allowing userID switching for Access Control tests)

## Convert techtree create format to go structs
Use the following `nvim` substitute commands to convert the format in text (first is for subtopic, second for edge):
```vimscript
'<,'>s/\v\{ \"tempId\": ([0-9]+), \"name\": (.*)\, \"icon\": (.*) \},?/SubtopicCreate\{ TempID: \1, Name: \2, Icon: new\(\3\) \},/g
'<,'>s/\v\{ \"from\": ([0-9]+), \"to\": ([0-9]+) \},?/Edge{ From: \1, To: \2 },\r/g
```
