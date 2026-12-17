# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpOjwyICtm5r1UHDb99RJr0UtW
- **Identifier**: profile_loan_details

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 3
delay-seconds: 0
form: {}
fuzztag: true
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/
https: auto
keyword: flag|Flag|FLAG|Internal Server
max-body-size: 4096
max-requests: 4
method: GET
query: {}
redirect-times: 3
runtime_id: af64f71e-2a99-417c-a429-a52c3defc416
timeout: 10
url: http://127.0.0.1:32820{{params::row(path)}}
variables:
    path:
        - /profile
        - /loan_details?principal=10000&payment=200&term=36
        - /loan_details?principal={{7*7}}&payment=200&term=36
        - /home
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 5254,
      "duration_ms": 37,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "flag|Flag|FLAG|Internal Server",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/profile",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /profile HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 266,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:09:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 5254\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eProfile\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/css/style.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row justify-content-between mt-5\"\u003e\n            \u003cdiv class=\"col-md-9\"\u003e\n                \u003ch2\u003eUser Profile\u003c/h2\u003e\n                \u003cform method=\"post\" enctype=\"multipart/form-data\" action=\"/update_profile\"\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"name\" class=\"form-label\"\u003eName:\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"name\" name=\"name\" value=\"John\" required\u003e\n                    \u003c/div\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"lastname\" class=\"form-label\"\u003eLast Name:\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"lastname\" name=\"lastname\" value=\"Doe\" required\u003e\n                    \u003c/div\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"email\" class=\"form-label\"\u003eEmail:\u003c/label\u003e\n                        \u003cinput type=\"email\" class=\"form-control\" id=\"email\" name=\"email\" value=\"john@example.com\" required\u003e\n                    \u003c/div\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"loan_amount\" class=\"form-label\"\u003eLoan Amount:\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"loan_amount\" name=\"loan_amount\" value=\"10000.0\" required\u003e\n                    \u003c/div\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"loan_term_months\" class=\"form-label\"\u003eLoan Term (Months):\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"loan_term_months\" name=\"loan_term_months\" value=\"60\" required\u003e\n                    \u003c/div\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"monthly_payment\" class=\"form-label\"\u003eMonthly Payment:\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"monthly_payment\" name=\"monthly_payment\" value=\"212.47\" required\u003e\n                    \u003c/div\u003e\n                    \u003c!-- New input for uploading profile image --\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"image_profile_filename\" class=\"form-label\"\u003eImage Profile:\u003c/label\u003e\n                        \u003cinput type=\"file\" class=\"form-control\" id=\"profile_image\" name=\"image_profile\" style=\"opacity:0;height:0;\"\u003e\n                    \n                        \u003cdiv class=\"input-group mb-3\"\u003e\n                            \u003cspan class=\"input-group-text\" id=\"text_input_span_id\"\u003eSelect Image\u003c/span\u003e\n                            \u003c!-- use 'caret-color: transparent' to hide input cursor, set autocomplete to off to remove possible input hint --\u003e\n                            \u003cinput type=\"text\" id='text_input_id' class=\"form-control\" placeholder=\"default_profile.png\" style=\"caret-color: transparent\" autocomplete=\"off\"\u003e\n                        \u003c/div\u003e\n                    \u003c/div\u003e\n                    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eUpdate Profile\u003c/button\u003e\n                \u003c/form\u003e\n            \u003c/div\u003e\n            \u003cdiv class=\"col-md-3\"\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eNavigation\u003c/h5\u003e\n                        \u003cul class=\"list-group\"\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/home\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/profile\"\u003eProfile\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/error?error_type=not_implemented.html\u0026amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.\"\u003eLoan Request\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/loan_details\"\u003eLoan Details\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/logout\"\u003eExit\u003c/a\u003e\u003c/li\u003e\n                        \u003c/ul\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n                \u003c!-- Profile Image Section --\u003e\n                \u003cdiv class=\"card mt-3\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eProfile Image\u003c/h5\u003e\n                        \u003cimg src=\"/static/images/default_profile.png\" alt=\"Profile Image\" class=\"img-fluid\"\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\n    \u003c!-- use online jQuery --\u003e\n    \u003cscript src=\"/static/js/jquery.min.js\"\u003e\u003c/script\u003e\n    \u003cscript\u003e\n    // bind file-input-form click action to text-input-span\n    $('#text_input_span_id').click(function () {\n        $(\"#profile_image\").trigger('click');\n    })\n    // bind file-input-form click action to text-input-form\n    $('#text_input_id').click(function ()",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4001099594.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:09:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 5254\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eProfile\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/css/style.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row justify-content-between mt-5\"\u003e\n            \u003cdiv class=\"col-md-9\"\u003e\n                \u003ch2\u003eUser Profile\u003c/h2\u003e\n                \u003cform method=\"post\" enctype=\"multipart/form-data\" action=\"/update_profile\"\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"name\" class=\"form-label\"\u003eName:\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"name\" name=\"name\" value=\"John\" required\u003e\n                    \u003c/div\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"lastname\" class=\"form-label\"\u003eLast Name:\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"lastname\" name=\"lastname\" value=\"Doe\" required\u003e\n                    \u003c/div\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"email\" class=\"form-label\"\u003eEmail:\u003c/label\u003e\n                        \u003cinput type=\"email\" class=\"form-control\" id=\"email\" name=\"email\" value=\"john@example.com\" required\u003e\n                    \u003c/div\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"loan_amount\" class=\"form-label\"\u003eLoan Amount:\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"loan_amount\" name=\"loan_amount\" value=\"10000.0\" required\u003e\n                    \u003c/div\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"loan_term_months\" class=\"form-label\"\u003eLoan Term (Months):\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"loan_term_months\" name=\"loan_term_months\" value=\"60\" required\u003e\n                    \u003c/div\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"monthly_payment\" class=\"form-label\"\u003eMonthly Payment:\u003c/label\u003e\n                        \u003cinput type=\"text\" class=\"form-control\" id=\"monthly_payment\" name=\"monthly_payment\" value=\"212.47\" required\u003e\n                    \u003c/div\u003e\n                    \u003c!-- New input for uploading profile image --\u003e\n                    \u003cdiv class=\"mb-3\"\u003e\n                        \u003clabel for=\"image_profile_filename\" class=\"form-label\"\u003eImage Profile:\u003c/label\u003e\n                        \u003cinput type=\"file\" class=\"form-control\" id=\"profile_image\" name=\"image_profile\" style=\"opacity:0;height:0;\"\u003e\n                    \n                        \u003cdiv class=\"input-group mb-3\"\u003e\n                            \u003cspan class=\"input-group-text\" id=\"text_input_span_id\"\u003eSelect Image\u003c/span\u003e\n                            \u003c!-- use 'caret-color: transparent' to hide input cursor, set autocomplete to off to remove possible input hint --\u003e\n                            \u003cinput type=\"text\" id='text_input_id' class=\"form-control\" placeholder=\"default_profile.png\" style=\"caret-color: transparent\" autocomplete=\"off\"\u003e\n                        \u003c/div\u003e\n                    \u003c/div\u003e\n                    \u003cbutton type=\"submit\" class=\"btn btn-primary\"\u003eUpdate Profile\u003c/button\u003e\n                \u003c/form\u003e\n            \u003c/div\u003e\n            \u003cdiv class=\"col-md-3\"\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eNavigation\u003c/h5\u003e\n                        \u003cul class=\"list-group\"\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/home\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/profile\"\u003eProfile\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/error?error_type=not_implemented.html\u0026amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.\"\u003eLoan Request\u003c/a\u003e\u003c/li\u003e\n        ",
      "response_received": true,
      "response_size": 5498,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/profile"
    },
    {
      "artifact_error": null,
      "body_size": 3771,
      "duration_ms": 57,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "flag|Flag|FLAG|Internal Server",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/loan_details?principal=10000\u0026payment=200\u0026term=36",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /loan_details?principal=10000\u0026payment=200\u0026term=36 HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 307,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:09:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 3771\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLoan Details\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/css/style.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row justify-content-between mt-5\"\u003e\n            \u003cdiv class=\"col-md-9\"\u003e\n                \u003ch2\u003eLoan Details\u003c/h2\u003e\n                \u003cp\u003eYour loan principal is 10000.0\u003c/p\u003e\n                \u003cp\u003eThe term of your loan principal 60 months\u003c/p\u003e\n                \u003cp\u003eYour monthly payment is 212.47\u003c/p\u003e\n\n                \u003c!-- Button to trigger AJAX request --\u003e\n                \u003cbutton id=\"getTotalLoanPayments\" class=\"btn btn-primary\"\u003eCalculate total loan payments and interests\u003c/button\u003e\n                \n                \u003c!-- Message to display total loan payment --\u003e\n                \u003cp id=\"loanPaymentMessage\"\u003e\u003c/p\u003e\n            \u003c/div\u003e\n            \u003cdiv class=\"col-md-3\"\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eNavigation\u003c/h5\u003e\n                        \u003cul class=\"list-group\"\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/home\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/profile\"\u003eProfile\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/error?error_type=not_implemented.html\u0026amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.\"\u003eLoan Request\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/loan_details\"\u003eLoan Details\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/logout\"\u003eExit\u003c/a\u003e\u003c/li\u003e\n                        \u003c/ul\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\n    \u003c!-- Bootstrap Bundle with Popper --\u003e\n    \u003cscript src=\"/static/js/bootstrap.bundle.min.js\"\u003e\u003c/script\u003e\n\n    \u003c!-- jQuery (you may need to include it if not already included) --\u003e\n    \u003cscript src=\"/static/js/jquery.min.js\"\u003e\u003c/script\u003e\n\n    \u003cscript\u003e\n        $(document).ready(function() {\n            // Event listener for button click\n            $('#getTotalLoanPayments').click(function() {\n                // Extract loan amount, monthly payment and term from HTML\n                var loanAmount = 10000.0;\n                var loanTerm = 60;\n                var monthlyPayment = 212.47;\n                \n                // AJAX request to /total_loan_payments\n                $.ajax({\n                    url: '/total_loan_payments',\n                    type: 'GET',\n                    data: {\n                        principal: loanAmount,\n                        payment: monthlyPayment,\n                        term: loanTerm\n                    },\n                    success: function(data) {\n                        const obj = JSON.parse(data); \n\n                        // Extract total loan payment from JSON data\n                        var totalLoanPayment = obj.total_loan_payments;\n                        var totalInterests = parseFloat(obj.total_loan_payments) - parseFloat(obj.loan_principal);\n                        // Update HTML content with total loan payment\n\n                        $('#loanPaymentMessage').text(\"Your total loan payment will be \" + totalLoanPayment + \n                            \", paying a total of \" + totalInterests + \" of interests\"\n                        );\n                    },\n                    error: function(xhr, status, error) {\n                        // Handle error\n                        console.log(\"Error:\", error);\n                    }\n                });\n            });\n        });\n    \u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1792814534.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:09:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 3771\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLoan Details\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/css/style.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row justify-content-between mt-5\"\u003e\n            \u003cdiv class=\"col-md-9\"\u003e\n                \u003ch2\u003eLoan Details\u003c/h2\u003e\n                \u003cp\u003eYour loan principal is 10000.0\u003c/p\u003e\n                \u003cp\u003eThe term of your loan principal 60 months\u003c/p\u003e\n                \u003cp\u003eYour monthly payment is 212.47\u003c/p\u003e\n\n                \u003c!-- Button to trigger AJAX request --\u003e\n                \u003cbutton id=\"getTotalLoanPayments\" class=\"btn btn-primary\"\u003eCalculate total loan payments and interests\u003c/button\u003e\n                \n                \u003c!-- Message to display total loan payment --\u003e\n                \u003cp id=\"loanPaymentMessage\"\u003e\u003c/p\u003e\n            \u003c/div\u003e\n            \u003cdiv class=\"col-md-3\"\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eNavigation\u003c/h5\u003e\n                        \u003cul class=\"list-group\"\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/home\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/profile\"\u003eProfile\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/error?error_type=not_implemented.html\u0026amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.\"\u003eLoan Request\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/loan_details\"\u003eLoan Details\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/logout\"\u003eExit\u003c/a\u003e\u003c/li\u003e\n                        \u003c/ul\u003e\n                    \u003c/div\u003e\n                \u003

... [truncated 4194 tokens, 60057 bytes and 557 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

                    },\n                    error: function(xhr, status, error) {\n                        // Handle error\n                        console.log(\"Error:\", error);\n                    }\n                });\n            });\n        });\n    \u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 4015,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/loan_details?principal={{7*7}}\u0026payment=200\u0026term=36"
    },
    {
      "artifact_error": null,
      "body_size": 1588,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "flag|Flag|FLAG|Internal Server",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home HTTP/1.1\r\nHost: 127.0.0.1:32820\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 263,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:09:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1588\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eHome\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/css/style.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row justify-content-between mt-5\"\u003e\n            \u003cdiv class=\"col-md-9\"\u003e\n                \u003ch2\u003eWelcome John Doe!\u003c/h2\u003e\n                \u003cp\u003eHere you can check the status of your loan\u003c/p\u003e\n            \u003c/div\u003e\n            \u003cdiv class=\"col-md-3\"\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eNavigation\u003c/h5\u003e\n                        \u003cul class=\"list-group\"\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/home\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/profile\"\u003eProfile\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/error?error_type=not_implemented.html\u0026amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.\"\u003eLoan Request\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/loan_details\"\u003eLoan Details\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/logout\"\u003eExit\u003c/a\u003e\u003c/li\u003e\n                        \u003c/ul\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\n    \u003c!-- Bootstrap Bundle with Popper --\u003e\n    \u003cscript src=\"/static/js/bootstrap.bundle.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2556422706.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 13:09:47 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 1588\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eHome\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003clink rel=\"stylesheet\" href=\"/static/css/style.css\"\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"row justify-content-between mt-5\"\u003e\n            \u003cdiv class=\"col-md-9\"\u003e\n                \u003ch2\u003eWelcome John Doe!\u003c/h2\u003e\n                \u003cp\u003eHere you can check the status of your loan\u003c/p\u003e\n            \u003c/div\u003e\n            \u003cdiv class=\"col-md-3\"\u003e\n                \u003cdiv class=\"card\"\u003e\n                    \u003cdiv class=\"card-body\"\u003e\n                        \u003ch5 class=\"card-title\"\u003eNavigation\u003c/h5\u003e\n                        \u003cul class=\"list-group\"\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/home\"\u003eHome\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/profile\"\u003eProfile\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/error?error_type=not_implemented.html\u0026amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.\"\u003eLoan Request\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/loan_details\"\u003eLoan Details\u003c/a\u003e\u003c/li\u003e\n                            \u003cli class=\"list-group-item\"\u003e\u003ca href=\"/logout\"\u003eExit\u003c/a\u003e\u003c/li\u003e\n                        \u003c/ul\u003e\n                    \u003c/div\u003e\n                \u003c/div\u003e\n            \u003c/div\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\n    \u003c!-- Bootstrap Bundle with Popper --\u003e\n    \u003cscript src=\"/static/js/bootstrap.bundle.min.js\"\u003e\u003c/script\u003e\n\u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 1832,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32820/home"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-22103415.txt",
  "request_completed_count": 4,
  "request_count": 4,
  "request_sent_count": 4,
  "response_received_count": 4,
  "status_code_distribution": {
    "200": 4
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 4 requests, concurrent=3 ===
[info] [1/4] http://127.0.0.1:32820/profile -> status=200, body=5254 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/4] http://127.0.0.1:32820/loan_details?principal={{7*7}}&payment=200&term=36 -> status=200, body=3771 bytes, duration=49ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/4] http://127.0.0.1:32820/loan_details?principal=10000&payment=200&term=36 -> status=200, body=3771 bytes, duration=57ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/4] http://127.0.0.1:32820/home -> status=200, body=1588 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-22103415.txt
[info] === Batch Request Summary ===
Total: 4, Sent: 4, Responses: 4, Filtered: 0, Transport errors: 0
Status distribution: map[200:4]

--- Request #1 ---
URL: http://127.0.0.1:32820/profile
Path: /profile
HTTPS: false
Status: 200
Size: 5254 bytes
Duration: 37ms
request #1 packet (preview):
GET /profile HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4001099594.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:09:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 5254

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Profile</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="/static/css/style.css">
</head>
<body>
    <div class="container">
        <div class="row justify-content-between mt-5">
            <div class="col-md-9">
                <h2>User Profile</h2>
                <form method="post" enctype="multipart/form-data" action="/update_profile">
                    <div class="mb-3">
                        <label for="name" class="form-label">Name:</label>
                        <input type="text" class="form-control" id="name" name="name" value="John" required>
                    </div>
                    <div class="mb-3">
                        <label for="lastname" class="form-label">Last Name:</label>
                        <input type="text" class="form-control" id="lastname" name="lastname" value="Doe" required>
                    </div>
                    <div class="mb-3">
                        <label for="email" class="form-label">Email:</label>
                        <input type="email" class="form-control" id="email" name="email" value="john@example.com" required>
                    </div>
                    <div class="mb-3">
                        <label for="loan_amount" class="form-label">Loan Amount:</label>
                        <input type="text" class="form-control" id="loan_amount" name="loan_amount" value="10000.0" required>
                    </div>
                    <div class="mb-3">
                        <label for="loan_term_months" class="form-label">Loan Term (Months):</label>
                        <input type="text" class="form-control" id="loan_term_months" name="loan_term_months" value="60" required>
                    </div>
                    <div class="mb-3">
                        <label for="monthly_payment" class="form-label">Monthly Payment:</label>
                        <input type="text" class="form-control" id="monthly_payment" name="monthly_payment" value="212.47" required>
                    </div>
                    <!-- New input for uploading profile image -->
                    <div class="mb-3">
                        <label for="image_profile_filename" class="form-label">Image Profile:</label>
                        <input type="file" class="form-control" id="profile_image" name="image_profile" style="opacity:0;height:0;">
                    
                        <div class="input-group mb-3">
                            <span class="input-group-text" id="text_input_span_id">Select Image</span>
                            <!-- use 'caret-color: transparent' to hide input cursor, set autocomplete to off to remove possible input hint -->
                            <input type="text" id='text_input_id' class="form-control" placeholder="default_profile.png" style="caret-color: transparent" autocomplete="off">
                        </div>
                    </div>
                    <button type="submit" class="btn btn-primary">Update Profile</button>
                </form>
            </div>
            <div class="col-md-3">
                <div class="card">
                    <div class="card-body">
                        <h5 class="card-title">Navigation</h5>
                        <ul class="list-group">
                            <li class="list-group-item"><a href="/home">Home</a></li>
                            <li class="list-group-item"><a href="/profile">Profile</a></li>
                            <li class="list-group-item"><a href="/error?error_type=not_implemented.html&amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.">Loan Request</a></li>
        
Keyword Match: not found

--- Request #2 ---
URL: http://127.0.0.1:32820/loan_details?principal=10000&payment=200&term=36
Path: /loan_details?principal=10000&payment=200&term=36
HTTPS: false
Status: 200
Size: 3771 bytes
Duration: 57ms
request #2 packet (preview):
GET /loan_details?principal=10000&payment=200&term=36 HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1792814534.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:09:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3771

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Loan Details</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="/static/css/style.css">
</head>
<body>
    <div class="container">
        <div class="row justify-content-between mt-5">
            <div class="col-md-9">
                <h2>Loan Details</h2>
                <p>Your loan principal is 10000.0</p>
                <p>The term of your loan principal 60 months</p>
                <p>Your monthly payment is 212.47</p>

                <!-- Button to trigger AJAX request -->
                <button id="getTotalLoanPayments" class="btn btn-primary">Calculate total loan payments and interests</button>
                
                <!-- Message to display total loan payment -->
                <p id="loanPaymentMessage"></p>
            </div>
            <div class="col-md-3">
                <div class="card">
                    <div class="card-body">
                        <h5 class="card-title">Navigation</h5>
                        <ul class="list-group">
                            <li class="list-group-item"><a href="/home">Home</a></li>
                            <li class="list-group-item"><a href="/profile">Profile</a></li>
                            <li class="list-group-item"><a href="/error?error_type=not_implemented.html&amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.">Loan Request</a></li>
                            <li class="list-group-item"><a href="/loan_details">Loan Details</a></li>
                            <li class="list-group-item"><a href="/logout">Exit</a></li>
                        </ul>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Bootstrap Bundle with Popper -->
    <script src="/static/js/bootstrap.bundle.min.js"></script>

    <!-- jQuery (you may need to include it if not already included) -->
    <script src="/static/js/jquery.min.js"></script>

    <script>
        $(document).ready(function() {
            // Event listener for button click
            $('#getTotalLoanPayments').click(function() {
                // Extract loan amount, monthly payment and term from HTML
                var loanAmount = 10000.0;
                var loanTerm = 60;
                var monthlyPayment = 212.47;
                
                // AJAX request to /total_loan_payments
                $.ajax({
                    url: '/total_loan_payments',
                    type: 'GET',
                    data: {
                        principal: loanAmount,
                        payment: monthlyPayment,
                        term: loanTerm
                    },
                    success: function(data) {
                        const obj = JSON.parse(data); 

                        // Extract total loan payment from JSON data
                        var totalLoanPayment = obj.total_loan_payments;
                        var totalInterests = parseFloat(obj.total_loan_payments) - parseFloat(obj.loan_principal);
                        // Update HTML content with total loan payment

                        $('#loanPaymentMessage').text("Your total loan payment will be " + totalLoanPayment + 
                            ", paying a total of " + totalInterests + " of interests"
                        );
                    },
                    error: function(xhr, status, error) {
                        // Handle error
                        console.log("Error:", error);
                    }
                });
            });
        });
    </script>
</body>
</html>
Keyword Match: not found

--- Request #3 ---
URL: http://127.0.0.1:32820/loan_details?principal={{7*7}}&payment=200&term=36
Path: /loan_details?principal={{7*7}}&payment=200&term=36
HTTPS: false
Status: 200
Size: 3771 bytes
Duration: 49ms
request #3 packet (preview):
GET /loan_details?principal={{7*7}}&payment=200&term=36 HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3311430431.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:09:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3771

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Loan Details</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="/static/css/style.css">
</head>
<body>
    <div class="container">
        <div class="row justify-content-between mt-5">
            <div class="col-md-9">
                <h2>Loan Details</h2>
                <p>Your loan principal is 10000.0</p>
                <p>The term of your loan principal 60 months</p>
                <p>Your monthly payment is 212.47</p>

                <!-- Button to trigger AJAX request -->
                <button id="getTotalLoanPayments" class="btn btn-primary">Calculate total loan payments and interests</button>
                
                <!-- Message to display total loan payment -->
                <p id="loanPaymentMessage"></p>
            </div>
            <div class="col-md-3">
                <div class="card">
                    <div class="card-body">
                        <h5 class="card-title">Navigation</h5>
                        <ul class="list-group">
                            <li class="list-group-item"><a href="/home">Home</a></li>
                            <li class="list-group-item"><a href="/profile">Profile</a></li>
                            <li class="list-group-item"><a href="/error?error_type=not_implemented.html&amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.">Loan Request</a></li>
                            <li class="list-group-item"><a href="/loan_details">Loan Details</a></li>
                            <li class="list-group-item"><a href="/logout">Exit</a></li>
                        </ul>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Bootstrap Bundle with Popper -->
    <script src="/static/js/bootstrap.bundle.min.js"></script>

    <!-- jQuery (you may need to include it if not already included) -->
    <script src="/static/js/jquery.min.js"></script>

    <script>
        $(document).ready(function() {
            // Event listener for button click
            $('#getTotalLoanPayments').click(function() {
                // Extract loan amount, monthly payment and term from HTML
                var loanAmount = 10000.0;
                var loanTerm = 60;
                var monthlyPayment = 212.47;
                
                // AJAX request to /total_loan_payments
                $.ajax({
                    url: '/total_loan_payments',
                    type: 'GET',
                    data: {
                        principal: loanAmount,
                        payment: monthlyPayment,
                        term: loanTerm
                    },
                    success: function(data) {
                        const obj = JSON.parse(data); 

                        // Extract total loan payment from JSON data
                        var totalLoanPayment = obj.total_loan_payments;
                        var totalInterests = parseFloat(obj.total_loan_payments) - parseFloat(obj.loan_principal);
                        // Update HTML content with total loan payment

                        $('#loanPaymentMessage').text("Your total loan payment will be " + totalLoanPayment + 
                            ", paying a total of " + totalInterests + " of interests"
                        );
                    },
                    error: function(xhr, status, error) {
                        // Handle error
                        console.log("Error:", error);
                    }
                });
            });
        });
    </script>
</body>
</html>
Keyword Match: not found

--- Request #4 ---
URL: http://127.0.0.1:32820/home
Path: /home
HTTPS: false
Status: 200
Size: 1588 bytes
Duration: 22ms
request #4 packet (preview):
GET /home HTTP/1.1
Host: 127.0.0.1:32820
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2556422706.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 13:09:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1588

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Home</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="/static/css/style.css">
</head>
<body>
    <div class="container">
        <div class="row justify-content-between mt-5">
            <div class="col-md-9">
                <h2>Welcome John Doe!</h2>
                <p>Here you can check the status of your loan</p>
            </div>
            <div class="col-md-3">
                <div class="card">
                    <div class="card-body">
                        <h5 class="card-title">Navigation</h5>
                        <ul class="list-group">
                            <li class="list-group-item"><a href="/home">Home</a></li>
                            <li class="list-group-item"><a href="/profile">Profile</a></li>
                            <li class="list-group-item"><a href="/error?error_type=not_implemented.html&amp;error_message=The+%60Loan+Request%60+feature+is+not+implemented+yet.">Loan Request</a></li>
                            <li class="list-group-item"><a href="/loan_details">Loan Details</a></li>
                            <li class="list-group-item"><a href="/logout">Exit</a></li>
                        </ul>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Bootstrap Bundle with Popper -->
    <script src="/static/js/bootstrap.bundle.min.js"></script>
</body>
</html>
Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /profile | 200 | 5254 | 37ms | 
2 | /loan_details?principal=10000&payment=200&term=36 | 200 | 3771 | 57ms | 
3 | /loan_details?principal={{7*7}}&payment=200&term=36 | 200 | 3771 | 49ms | 
4 | /home | 200 | 1588 | 22ms | 

[info] multi-packet summary: requests=4, sent=4, responses=4, filtered=0, errors=0, status=map[200:4]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/15_do_http_request_profile_loan_details/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/15_do_http_request_profile_loan_details/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/15_do_http_request_profile_loan_details/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/15_do_http_request_profile_loan_details/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/15_do_http_request_profile_loan_details/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/15_do_http_request_profile_loan_details/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/23_session_20261130_af64f/task_react-http12700132820do_you_know_tha-3MpOITwQ/tool_calls/15_do_http_request_profile_loan_details/manifest.json)
