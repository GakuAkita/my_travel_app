# API request and response

How a request travels from the UI to the Go backend and back, using sign-in as the example.

> This is the target design. `ApiClient` currently returns the raw `http.Response`;
> the status check, JSON decoding and `ApiException` are not implemented yet.

```mermaid
sequenceDiagram
    autonumber
    participant VM as ViewModel
    participant Repo as AuthRepositoryGo
    participant Api as ApiClient
    participant Go as Go backend

    VM->>Repo: signInWithEmail(email, password)
    Repo->>Api: postJson("/v1/signin", body Map)
    Api->>Api: Add headers, jsonEncode(body)
    Api->>Go: POST /travel/api/v1/signin

    alt 2xx success
        alt Web (X-Client: web)
            Go-->>Api: 200 user JSON + Set-Cookie session
            Note over Api,Go: The browser stores the HttpOnly cookie
        else Mobile
            Go-->>Api: 200 user JSON with token
        end
        alt Body is empty (e.g. 204 from /v1/signout)
            Api-->>Repo: Empty Map, without calling jsonDecode
        else Body has JSON
            Api->>Api: jsonDecode(body)
            Api-->>Repo: Map
        end
        opt Mobile
            Repo->>Api: Set sessionToken
        end
        Repo-->>VM: Completes normally
    else Error status (400, 401, 409, 500)
        Go-->>Api: Status + message JSON
        Api--xRepo: throw ApiException(statusCode, message)
        Repo->>Repo: Convert by statusCode
        Repo--xVM: throw AppException(user-facing message)
    else Network failure (no response)
        Api--xRepo: ClientException from http
        Repo--xVM: throw AppException(user-facing message)
    end
```

## Responsibilities

| Layer | Responsibility |
|---|---|
| ViewModel | Catches `AppException` only and shows its message |
| Repository | Chooses the endpoint, converts `Map` to a model, converts `ApiException` to `AppException` |
| ApiClient | URL, headers, JSON encoding and decoding, status check |
| Go backend | Returns JSON, with `{"message": "..."}` on errors |

## Notes

- After sign-in, mobile sends `Authorization: Bearer <token>`. On web, the browser sends the session cookie.
- The same status can mean different things per endpoint. For example, 401 is "wrong email or password"
  on `/v1/signin` but "not signed in" on `/v1/me`. This is why the repository does the conversion.
- `/v1/signout` returns 204 with an empty body, and `jsonDecode('')` throws a
  `FormatException`. `ApiClient` must check for an empty body first, or a successful sign-out looks like a failure.
