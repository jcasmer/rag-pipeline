# Common API Errors

## 401 Unauthorized

Your API key is invalid or expired.
- Verify your API key in Account Settings
- Generate a new API key if needed
- Make sure you are sending the key in the Authorization header

## 429 Too Many Requests

You have exceeded the rate limit.
- Default limit is 100 requests per minute
- Implement exponential backoff in your client
- Contact support to request a higher limit

## 500 Internal Server Error

An unexpected error occurred on our side.
- Retry the request after a few seconds
- If the error persists, check our status page
- Contact support with the request ID from the response