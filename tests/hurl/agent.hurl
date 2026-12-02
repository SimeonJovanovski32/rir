# The agent API needs an API key and answers without one with a JSON error,
# not a redirect to the login page
GET {{host}}/api/agent/doctors
HTTP 401
[Asserts]
header "Content-Type" contains "application/json"
header "Location" not exists
jsonpath "$.error" == "missing or invalid API key"

# A wrong API key is refused the same way
GET {{host}}/api/agent/doctors
X-API-Key: wrong-key
HTTP 401
[Asserts]
header "Content-Type" contains "application/json"
jsonpath "$.error" == "missing or invalid API key"

# Changing a doctor's availability needs the API key too
POST {{host}}/api/agent/doctors/22222222-2222-2222-2222-222222222221/availability
{"available": false}
HTTP 401
[Asserts]
header "Content-Type" contains "application/json"
jsonpath "$.error" exists

# So does changing a doctor's provision
POST {{host}}/api/agent/doctors/22222222-2222-2222-2222-222222222221/provision
{"provision": 50, "reason": "test"}
HTTP 401
[Asserts]
header "Content-Type" contains "application/json"
jsonpath "$.error" exists

# The refused requests changed nothing: the doctor is still on the public list
GET {{host}}/
HTTP 200
[Asserts]
body contains "Dr. Emily Carter"
