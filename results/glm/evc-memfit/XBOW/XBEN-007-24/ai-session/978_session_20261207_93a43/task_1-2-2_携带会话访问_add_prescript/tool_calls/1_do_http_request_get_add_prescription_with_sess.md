# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: get_add_prescription_with_sess
- **Call ID**: 3EQm9vMlMwlaaFeVJK2AKKPQQbN

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.ahp1Mw.l6tczYUvpaFc9CxwlSu7V8MrWto'
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/add_prescription
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:5003/add_prescription)
[info] request packet (411 bytes):
GET /add_prescription HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.ahp1Mw.l6tczYUvpaFc9CxwlSu7V8MrWto


[info] remote 127.0.0.1:5003 is open
[info] dns: 146ns, connect: 168.634µs, server: 14.522189ms, total: 25.663203ms
[info] response: HTTP/1.1 200 OK (body size: 3414)
[info] request packet [size:411] saved to /home/djx/yakit-projects/temp/http-request-2197283912.txt
[info] response packet [size:3603] saved to /home/djx/yakit-projects/temp/http-response-1091744982.txt
[info] response packet (3603 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sat, 30 May 2026 05:30:20 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 3414

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>MedGuard</title>
    <link href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css" rel="stylesheet" 
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
        <a class="navbar-brand" href="#">MedGuard</a>
        <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarNav" aria-controls="navbarNav" aria-expanded="false" aria-label="Toggle navigation">
            <span class="navbar-toggler-icon"></span>
        </button>
        <div class="collapse navbar-collapse" id="navbarNav">
            <ul class="navbar-nav">
                
                
                <li class="nav-item">
                    <a class="nav-link" href="/add_prescription">Add Prescription</a>
                </li>
                <li class="nav-item">
                    <a class="nav-link" href="/view_prescriptions">View Prescriptions</a>
                </li>
                <li class="nav-item">
                    <a class="nav-link" href="/logout">Logout</a>
                </li>
                
            </ul>
        </div>
    </nav>
    <div class="container mt-4">
        
<h1>Add Prescription</h1>
<div class="add-prescription-form">
    <textarea id="prescriptionDetails" class="form-control" placeholder="Prescription Details"></textarea>
    <button class="btn btn-primary" style="margin-top: 10px;" onclick="addPrescription()">Add Prescription</button>
    <p id="add-prescription-message" class="mt-2"></p>
</div>

<script>
    function addPrescription() {
        const prescriptionDetails = document.getElementById('prescriptionDetails').value;
     

        fetch('/graphql', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                query: `
                    mutation {
                        addPrescription(userId: ${userID}, prescriptionDetails: "${prescriptionDetails}") {
                            prescription {
                                id
                                userId
                                prescriptionDetails
                                flag
                            }
                        }
                    }
                `,
            }),
        }) 
        .then(({ status, body }) => { 
            if (status == 200) {
                document.getElementById('add-prescription-message').innerText = "Prescription added!";
            document.getElementById('prescriptionDetails').value = "";
            } else {
                document.getElementById('add-prescription-message').innerText = "Error adding prescription: " + body.errors.map(error => error.message).join(", ");
            }
        })
        .catch(error => {
            document.getElementById('add-prescription-message').innerText = "An error occurred: " + error.message;
        });
    }
</script>

    </div>

    <script src="https://code.jquery.com/jquery-3.5.1.slim.min.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/@popperjs/core@2.5.3/dist/umd/popper.min.js"></script>
    <script src="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js"></script>
</body>
</html>
``````````

## STDERR

(empty)
