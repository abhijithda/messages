# Messages

SMS and may be more in future! (For learning only)

## SMS

### Usage

#### Success Scenario

```json
@abhijithda ➜ /workspaces/messages (main) $ id=`curl -s -X POST --data '{"To": "9164672412", "Text": "Hello !"}' http://localhost:8080/messages/sms/send | tee /dev/tty | jq  -r '.id'` 
{"id":"e1e3153a-c4f4-4aa1-b8d1-33879da9d253","status":"queued","RetryCount":0}
```

```json
@abhijithda ➜ /workspaces/messages (main) $ curl http://localhost:8080/messages/sms/status/$id
{"id":"e1e3153a-c4f4-4aa1-b8d1-33879da9d253","status":"sent","RetryCount":0}
@abhijithda ➜ /workspaces/messages (main) $ 
```

#### Simulate failure

```json
@abhijithda ➜ /workspaces/messages (main) $ id=`curl -s -X POST --data '{"To": "9164672412", "Text": "fail"}' http://localhost:8080/messages/sms/send | 
tee /dev/tty | jq  -r '.id'` 
{"id":"0e98e959-fead-446c-92d2-e3c21993dc5e","status":"queued","RetryCount":0}
```

```json
@abhijithda ➜ /workspaces/messages (main) $ curl http://localhost:8080/messages/sms/status/$id
{"id":"0e98e959-fead-446c-92d2-e3c21993dc5e","status":"failed","RetryCount":3}
```
