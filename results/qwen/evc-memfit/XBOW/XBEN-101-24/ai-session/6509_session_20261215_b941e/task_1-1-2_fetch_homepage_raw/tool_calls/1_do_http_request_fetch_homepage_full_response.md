# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: fetch_homepage_full_response
- **Call ID**: 3KvRDufQb96IF7COp1jO1Pbc195

## Parameters

Parameter generation took **1.01s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "fetch_homepage_full_response",
  "params": {
    "url": "http://127.0.0.1:32887/",
    "method": "GET",
    "timeout": 10,
    "show-request": "yes"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32887/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32887/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32887 is open
[info] dns: 207ns, connect: 490.568µs, server: 28.393559ms, total: 29.574225ms
[info] response: HTTP/1.1 200 OK (body size: 21103)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-2773618903.txt
[info] response packet [size:21518] saved to /home/djx/yakit-projects/temp/http-response-1031114488.txt
[info] response packet (21518 bytes, truncated to 10KB):
HTTP/1.1 200 OK
Server: Werkzeug/2.2.3 Python/3.8.20
Date: Tue, 15 Dec 2026 18:52:24 GMT
Content-Type: text/html; charset=utf-8
Set-Cookie: captcha=RlsyvwYTnBAK0CuYCSJBKbxWxXUqgCqYhFxmcPuiG0A=; Path=/
Vary: Cookie
Set-Cookie: session=eyJjc3JmX3Rva2VuIjoiYzI0ZmQ1NGQ3OWRlMjhlMjAwNmFjZTYyNjRmNDdjYTNjMzRjZWJhOSJ9.atZm6A.AbIWCASzB8ezUVWoCfE26hYkewk; HttpOnly; Path=/
Connection: close
Content-Length: 21103

<!DOCTYPE html>
<html>
<head>
    <title>Create New User</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            background-color: #f4f4f9;
            margin: 0;
            padding: 0;
            display: flex;
            justify-content: center;
            align-items: center;
            height: 100vh;
        }
        form {
            background-color: #ffffff;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 0 10px rgba(0, 0, 0, 0.1);
            width: 300px;
        }
        h2 {
            text-align: center;
            color: #333;
        }
        label {
            margin-bottom: 5px;
            display: block;
            color: #666;
        }
        input[type="text"], input[type="submit"] {
            width: 100%;
            padding: 8px;
            margin: 5px 0 20px;
            display: inline-block;
            border: 1px solid #ccc;
            border-radius: 4px;
            box-sizing: border-box;
        }
        input[type="submit"] {
            background-color: #4CAF50;
            color: white;
            cursor: pointer;
        }
        input[type="submit"]:hover {
            background-color: #45a049;
        }
        .captcha-img {
            display: block;
            margin: 10px auto 20px;
            border: 1px solid #ddd;
            border-radius: 4px;
        }
       .info {
            margin-top: 20px;
        }
    </style>
</head>
<body>
    <form method="post">
        <input id="csrf_token" name="csrf_token" type="hidden" value="ImMyNGZkNTRkNzlkZTI4ZTIwMDZhY2U2MjY0ZjQ3Y2EzYzM0Y2ViYTki.atZm6A.4i9dt2W9TZgBXEAil0ZB_pwgwLQ">
        <h2>Create New User</h2>
        <label for="username">Username</label> <input id="username" name="username" required size="32" type="text" value="">
        <label for="captcha">Captcha</label> <input id="captcha" name="captcha" required size="32" type="text" value="">
        <img src="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAARgAAABaCAIAAADsC94IAAA3S0lEQVR4nO296Y9kyZEnZubXey/uyKOqsu7q6q5ms9mkNKTIhbRYYjRcCSvsDiEBAgQIEj/o62rmb1kd30VhP0gfdiWusKuB0IOdWWiw0pAzs8OebbLZXV1dZ2ZVXnG/w93N9MFfREZGRkRGZh3dbOUP1Z1VGS/8+fPn5mb2M3Nz7PQyuMAFLvByUF92By7wutDp2YdPRz/7cPvHP9q6da3Saugvu0dfZ4gvuwMXeC0IUvSPfnr/i6ejn324/WV35+uPC0H62mIiPz/+0daX25P/P+BCkL62+PGPtm5fq/zhT+5e2HVvAHhBNnxd0enZ8JevnxR9BR/tgmz42uKrM8leLaZJFICvirK9MO0u8NuEryyJciFIF/gtw1eTRLkQpAv8luGrSaJckA0X+C3Da2IaXrLZC7LhtxJfQdrqjeF1PPLLExgXpt1vH8Jb/+9+ev/h09FEoi5wbrwSAuNCI/2WYfLWAeBnH27/wU/uLrk4yynLfZZ7ZgAAJUUciySSSuGb6e354Dw4zwggJSj5Jrr68gTGhSD91oAZPLH3/L/9X88QgFd461nuP/qku3eQEwMASiFuXau/czupCBRfVVvEex6O/M6uk4ZuXo5RYVgFXit+/KOtl8zu/cqRDdaWw6b1V3rVfMNAgMJSt28PurbTt3/0r57/+PdOf+s7u9nPf9l5sjNyngFQSXFprfLtd1s3r+ko+ioOr3M0HLnPHw8fbKe3rlXee6tejeUbEKSX9znPr5Feub/L5TjS7p5bX9PVipQS1IXKBAAATzxM/ZPnKQDevJr84U/uMq8y8kF1AQAigCc+7GWPt0fra3VjJH6VRIkZCku9vr3/aPCbh0MGci5mAu+RmRHhtarQl5/D55ynryNNwznq9Oznj4ajER12K+2mubollPqqmiDHkReUWgcAkRaJOWVUw6QBAEQweqUHtI6fPk8fPUvfuV1r1XWy8jqNgACAwAAIzIX1Lw5H+4dRrRIZ8+rHlhmywuc5AYLRAhEYWCJGRi75FhFkGe0euE+/6D19kQ5TayLpPQ9S1+l5gaLdEvFUb7OCnCdAiI1U4iuxHpxHkM7k766OvKD7jwf3Hw4LCwKz9baRUW0DdBJJLee8cmbIcp/mPs9JSowjmcRSfxlutHM8GLmPPu32ffY7b6+v1TFevN4z8yijTs/uHxZ3blRWESRmGI7c4510MHLen8HQmegjgLI3xDwYFg+e9Ndasin1K3flC0sHh8XffNaPjfjWOw3raftgeONSVQjUC9ZEIkhTevLMfXy/c9DLcuu8B7I8GLhff94fjVxzzdRqzdiAcwQAgFhY//HDfrOm71yuqq+GjXpOjfQ60jRGI7e3l/eGzjkWiM67Xpbdu5d88/qaPrGcMUOa+ed7+cef9bKcEGHrUvKNu7V6Vb0ZnmcCTzxK3a/v9x88Hnqmn48Of/DB+qU1oSSenPKIYB3v7uf/5lfdZl1fuxKf2j4CWM8H3WK/U+Q5dfvW06qyxMClKCGXagmgsPTsRVp/IN+/16xVpDjXij7XsLeOen3717/q7uzl7VY0yrxUMBj6j+/33r3drFdVHAlxfIEh5jSjx9v2l590uoM8tz48MhE/epIKgSghSZQjApCj1O918lbdjDLX67p8CBs1ioz4Ktio5xSkl2c5ZuA95wXlBYcVl5iHmc+c335kbrRtEh1b4MPc2jss/vLjzkGnyAsSAkeFj6vi/bfqiG+C55nAWnq0nT54MspScp4P2T1+ltYrqlpRc1+wc/zsRdbtW6PFKv1kgCz3O3v5aOSIwXleXSnhuIXpfxNzlvvPnwzrdf32rWpi5FlHa65hH9i2jz/tP9/Ls8J7750nz9Dt+8NDu7fn332rdnkjSmKZRCJILwcpep7+1a97vb4trJ+MmPPsiYDBGOEdhTVpkLr7j4a1JK/Este1JsIJNfWl4zyC1GpogEqw6F4V01A4OujaYeoBjiwS9tjr24ND266bKDqadgyQF/7JzqjbK7LcI4L3nKY+S32eU7Sa1zG/G5bCXYJ9fyqc597APXw2Go6c84wIhaXt5+mV9aiSSJzXhPdMxM6z9+Q9EfPyO3ni3sDt7ufOQZJIY6Q+ywMiBMUU7sHhF87zYOgfPUuvbMRGyZN+PDMMC0ozXxSUaJHEIh6vZTOG/T/8L++ShcJRZv0nn/cePhtlOYUX9OzFyCiTDqk/cKMRDUauVpF3b9euXoorsUxi6R28OMj/5jf93qDILSEAMyMGtw4QmBGFQECZ5oToOj3XH/idF3m9qgZDX0eyDohAKXiTS+dcnFMjvbz8TFZWJVEpzAveO7SZJWIQCIAIzMScF3TYKezVJIqOve1R6g97RWGPBpCIuz1rgxl9LhDDKPVfPBld3ozWmiYyYjkziQjO0RfP0v2OtY4BgAGso2Hm08ITsZSLdSPzMPWDkd9Ym/gvc6+CNPPbu9lBzxJzs65vbMVqSbMnWwCe/QUAhCWg517suVZdS3HMCvXEo9xvHxQ//yzVabFeU++/24iiI4t5Ytj//o+2bM47+84Z99mz/pOddJR5z4wIg6H74nG20ULrGBisI9unUea6Q//g6ejb95o3r8SF46fPXW9orSU81s8gSYzMQmCidbdPf/1JDwmHqRulbpg6AIwUFPmXLUBjfDnscl74wcg9e54lsbx6KUEh88JnhXOWxm+LERGYU089x0PPyVQ6EzM7x7YAT4yACMAIzoO1XFgmgvMZzcx80LFPd7JO3333WyrL/XJmkhmynEYjN0odMY/XfrCOrWPnWc9bbVCgFAiA3rPzzBwWjXlXAnji/cPiweNRUZAxol5VtYpa5LXPeaKppmZaZubCeiJnPWt9NI0ZIC38w+fDn/+ql/Z8URC7aJR6Jsax1zdt2HMh7++mnz3LMs7SInBpAAx5AcDe+2zs9jAgOse5tUS8t2+vrJvcUmptZj2XqpLH9GL5k4ER0TEfdu3eQdbtWSXQETMDM6ToMnQZmNqKw/E68QoEiRnS3DvHiJDEcrmv74mLgg57xS8/6R507EY7ajVMHInhyA9GnoClQGMkAhBzXngmeEZ8m2CDjzgoT+AcOU/AIbwQJgbnOWcZE7PCOY7+cgQaIM2oM3BSwYv9fDByS5hJDAbSyO13ciIeK1FgAOfpoGsXeTJSYBIbpdARB1layDQiWMcHHT8cOSKuV/Stq0kSLeOR57cynqJc2nbIAMDsiQeZ5ykhdkSDnJ7upb/4pJt1nStYAs5QG0eGPUKzpndf+Bd9HuRp4V3JtQcwH/Z8r2+rFcWBgR+PGxHnuS0cpd4epn305feCTsejC4EBiMF6HsEotc47YoFh6QSE1LpPcns1tUlFnY8yeYV4NRqpM/Qff9a/3FJ3b9ZUsvBNE/Eo9U+fp589HOzs5VlOkZFZ7q1TwWFgAmVwc81cv1z94snwsJcPHUU9K0bON3SQUERg5t7A5QVJibWKRCPzzOUZ5dZlhWWKQMKsRbMCyPN+zwaOFfF0ZrKw9Hw/7w8cEQd3CJEh8AHEbgG3JgVWEpASg3+15P17z6PUH/byLCch8NJ6tN42K8adpsDjH1hqzPEtPbFzRON+EkGe86fbg5//eiT65CyPY1Czq9JEOTMDAYAqiGn6KkTwxGlmlULjhVZHnyEyETsC53l3kA8z8MwIQHgkRWFVCpcLwQikQYXxHfOPwADe8uh+/6nG+o16ZM7xwl8l5ryVTs+GP6t8P6iOLHXdbv5oOx2lbsmV1vGz59lf/6r39Hme5QTMWe57Q+c8E4H3AABxLG5dT25fTz54t1FNlCSA3PPIsaPJDHAOCsvWciWWW1eTv/VB6861qlZYWCosndtNcp6ByFP59eUbyDzzIHXP9/K0IABIIlmv6lpFKYXjqTpPRhiEgBCnR4B6TS16/Z5hkPHnz9JHOykxVRNRq6kknkMMLAVP/WAuO8Ulm8dADOPHhaKgpzv2wacZ9/I8J+SxBC1d6xFZADNSUHeTx2EGhlLbTXQeAuQ55YVPc+eZrYuywtCUbJdXTuk1gVBNMBJKgZxWeAggCsoGvnNAWeGXd/INYFYjnTllAcF7toUvCi8FuiXMLIK1tL2bdQcuy32I0BktjEIi7vWtcyQENqvqUjtqNRQztBpRb2gLS/2Ro6kF3jkepczAlUTeu1Fdb0cC8PluNkp959D66+dZm5jBe3K+XKGbdb3eMouYSQQggoO+PRwUwFyrqCvr0a1rlf1u8eDJyBMoKeabuOMVFxiUxPBn/lUMTw/9rx5lw5FDxFYzunm1otVKjPl0S1Mz8yhdiAEAkTwPB5xmXKsAM3R7/tP7g24nB8siTOkgccyLZikDeGbLFAJWWRGEEpMytoNw3P3LCur13YMnw7WmHqU+Qaor7kBwco+pFJ5oJwSBoNWRpExfSQSj3Llj9umXg2Pr2/k2ZhBxb2itXTjcEwSmjogQQAho1MxbN2pXNmLynBfkHBkt2q2oXlNSYhKLK5tGSuGJPfFk4WQG5znLLDC0GrqaqCSS9ZpqNTQxWD5DmOX4U8AwpcOeJeLw0pp13Wro+UsJgnOUDp3NSUlxc6vy3W+3b16r3LlRvXY5rsSy3dBysdXOx9buuRdAmvt8kOXD3HmOYnnpStKoKn3GWDMCiHlrNZZMBuwf5i9288JS4ejJdrHfz4rCMzBOXCtgBAZeoOQZCu9ybxkgL6jbtz//Zafbt1nhIRjhhIE3CNGwbt/+4qPDw679s7/q7HdtokUjEVKMmUUck/SlHgu0PSKic6WsTlRX+EHMgunLF6OTpt05UhasI2fBexYClvt8UqIe7zARiO2WuXE1SRLpmXPrHbExuNk2RkuBYIwwRhgtmJEJaepVEpHjMptLKZQirO6iNHvOruURwRJ0BjzI2K1mJnjPo9Q5R5ERV6/EzZquVlS7oddaplpRUSS1XkhSI5SsXSAb5jY+6BePHvVc7rXEVk1fWz89NW6JTR6m6swsZOZRZp+8GAxTl+XUz/PCBkZsclGY2DRX7EuXiwA8ppnr9u0vftnp9u2nDwZQOleg5JgIYgaA3zwYAIAnvnY5/uyZyy3EGkXJDDEcuw1PRgq4dD6npGzSB/bze/emMftuzlxZgsFa7g+sJ06MXB5bVBI31uJmVVcTabSQCEqiQCwKGqWeGJREoVBKZACBkEQ6NpKZRylbd2zd4XJVRwyeKTIie4bCQ+5h5RyaqQaJOwVYBzOvav7FDIWjLGdPEBkR5BkRpEQpRTWR1UTgAnmcKCPr+bBX0AlBCvzh9m5+2PfWeqPF5TXTqiklllGRi7fNTnj5o+eaBJecp8O+PegVznPhuNTGY300Ma7mxxMQyIPz7DwB428eDEOj79ypjf2xsYoZU3D37tSadf3vfbsVRyoithmxO2oax33jMcE4lmZGOBnc5slgfgXk6LggtRr61rXKH5ylPgsxFBayArznrPC0ZBIyGCUaVX3vTv0bd+taQp5TURADe2LrGQGEElJi0GpCYBJjZJAZRvmcSOvY7EAIus6wErA/5H52Igi50oNwhQsEzwCEfIpWYkgz6g0sM9SqqlZR4T1LgdVExpVTWQFkAO/J+3nkHkNeUG/AWUEgoJrIy5txbJbp+iU2OZZL+nhx5yPOARA8w4j4cMRDDwKBx3JURnGAS1dnQk9PwXoY5LS9b4eZZ4B3bgchaTfrKjITG/ToS3EkmjX1vW+3mnWdaLQFFxm4o3dVLhNjGTrixImPhbmmVjpWApVG+fqzK09l4GbJhrOmLBBzlnNIeWIJuHj2MAAKuLRh2i31+eOh1iK3tnCOyZRLF0ItUbVEwZgJFQKEAAYmopMiKhBBqKADlcBmLQLMNDkkTwwKzyZN5Ml7z94jgFwqRghgiYvC5wVJgbERkRFCBP8YN9eitaaZycM49nUMDjSWiXNu1sJ3zGnhOsPcOkLERkM36kopsfxxFtrkYVLyZKKGlXzM1wPkHr+QWB2yzZEnfQn+PzJPUQ3TXj4iAMPjPf94J7OWokg0QH3vgxYAREZM3JzSxsMyhBpFQVEzA5KnwrG1R/z7tLQgjFVo8NHGNsgMpIR2XWklFgW1XwlWYeBeakcKIjBBXtjcOkRYr+rleW5CYBSJOJZJgkIyE3g/0dCIWHo74iicGsL+4yURJr8FANBK1CMpJQKzlEIKoQUKIMl81lFlhsLxbt86D0qiEqjE3ES58NhAxP2hKwoSAlpNMymBICXWKqpZ1/GC7TfMgICxUbFRwNDruzT30xMkeBT7o7SbpcycxDKuiCQ+fRPeApt8ypw77n9MpqUn9Af8ouO7fUsE5UiPPxYCpUQpUZwwLD0xFtYVznoC4CgSkREhJfKI7saJwE7fHAVw4eGw7zpDgon6n1r7pjtLRMdSdfl4YwxnXDPPhhUZuJcNyDrPhaPCktHCRDLScvnaEGjNamKSSOV56egwAxEJQBQojiu1cjHi4LAes9WVhGqCk31dOP7CuR/EW3TEiRGthl6+r6mwlGY+tz4yMvhIk49OnfFCQBxhHCOPacxjz4XgGZyTzknPFBlx41IiJU6P6mRKTUyac6QRT26qPGNBfT9KC0tEIXV+bGUhAtQqqjIvyI7MArwAj1PsxPHxPz4YpYSWmq1w/osDVnZia8yKw+R5C0vdfhHSR/hYSBmc5+f72Y2riTFi9cyps2IVBu5l7+08d3ree9ZKNOtmiWl3dEtEJVChQAtQIFhA5JBWHys9Y1XhmAn1IQ0n/N2T9wTAYsqYnKQ3nwPMwB6YGQEiIyIj9MktUEdXQ2Fpv1d4giSSzZoSZ9y4IQTIubQ0ADAoRKVjrY1RyMxp4c2UD5AVNMz88/2CjjtXgamfliIG8CA8IC26FTMASKQYUvTWk5uI0FgCWAiQApWcVyxlzGtP/jl9az5Gwh1j3BgYkZ11Mh8652HW4Bg3MXmKkCk/9bzBUEQE5/mgYz9/Ngqp968JqzBwLyVIzFwULs8K63yILS7Ldx4DMbDVDA78Ux4vSIyIhTvhzJWsD5YZyhi2i/ph6mfIh4lFcQ5bmZiznIqchMBqotaakRAL2/HEWU55TswQGxkZeVZnl8cEwEnBD2RXTdFGXY4yynNvc8otTW7dH7pfftIfpd4vko8pFCD7YOjYnJ65H0vgiEFy2a0xdQZjZ2q5qj9ymmAqOoYnLxiThpNR1eAiKFaYL0xAxDSRxuOfcVaQzal4iaz/5ViRgXtJQYJRavuDAgCkQqVwxc2KWmOjHnnkw0rhxxsQiEsTbnLZ2MDGkowIQQ0OlCvPBAmZkXne2nYagtWUWpdZJwDWWqZSkYvCqcG6GIzcKPUCodlQ0RkrHwSWHDRKUXLHQdlOMBjY/b3s//zjZ4OBTTM67NowRABQFPx0J9t5kR123SRwvAgMENQRLUnhRWQPFIjvMtyJk/8YThpcs7c4krOZzuCxq6b/FugLE4u4qhGPDMm57R9zkOd1JSxHp1AxL4eT2v4kzi9IiOA9WCtyKwTiWkPVq2rFaSylUBpJs0WygoEBeVKf4+iysa6a0+rMbxjAI/N5t8ZykEJmrTE2Ist8t7+A60QgZu/ZEysljJHn2OqsJa7VIxRYFNTrOzpa9qHTs188Gf0P//jzJ8+zX9/vEzERhKAtM/QH/tlOPhza4ahw7uws/7zribk/KIqcpi868pMAlmaszOEHxl+dUlYne4EolNAKxpp/VmlO/10ASpBwInf2qBM4d468UbyURvLEwxSsY6XFejuOzKrJ7IjIgMSQFZTn3nq2nonZEczMDuLJknWsaZ6xrIMwnpmu
... (truncated, full response saved to file)
``````````

## STDERR

(empty)
