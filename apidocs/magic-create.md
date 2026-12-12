# Magic Link Creation
To be able to create a magic link, the following conditions need to be fulfilled:
- You are logged into StudyPhoenix as a regular user (unless `MAGIC_KEY_NO_LOGIN=true` is set)
- The `MAGIC_KEY_API_KEY` environment variable is set to a string of greater than 20 characters
- The key provided there is in the request body

If those conditions are fulfilled, you can create a new user and magic link combination (or multiple simultaneously).
The endpoint returns a list of the magic keys in the same order as the users in the array you sent to the backend
