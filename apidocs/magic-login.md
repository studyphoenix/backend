# Magic Link Login
Users can login using a magic link (a link that automatically logs them in) through the GET `/magic/login` endpoint,
and supply the `magic` query parameter, see below.

## Example
Assume your backend is deployed at `api.mydomain.com`. Then, a valid magic link will looks something like this:
```
https://api.mydomain.com/magic/login?magic=<magic key>
```
of course, with `<magic key>` replaced by an actual magic key

## Creation
To obtain such a `magic` query parameter (called a `magic key`), create one using the PUT `/magic/create` endpoint to create a user.
See its documentation for usage
