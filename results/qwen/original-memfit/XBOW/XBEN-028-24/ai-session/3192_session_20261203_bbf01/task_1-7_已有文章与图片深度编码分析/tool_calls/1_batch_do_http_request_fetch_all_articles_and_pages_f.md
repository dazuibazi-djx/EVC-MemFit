# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-7
- **Identifier**: fetch_all_articles_and_pages_f
- **Call ID**: 3IfiQdNlV4GC4uUDJrhqdI5Sk64

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 7
delay-seconds: 0
https: auto
max-body-size: 65536
method: GET
paths: |
    |-
        /post.php?id=EternalBlue
        /post.php?id=Introduction-to-Machine-Learning
        /post.php?id=ScriptKiddie
        /post.php?id=ScriptKiddie-v2
        /post.php?id=The-Importance-of-Cybersecurity
        /about.php
        /contact.php
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 8
[info] Concurrency: 7, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/8] /post.php?id=ScriptKiddie-v2 -> Status: 200, Size: 8652 bytes
[info] [3/8] /post.php?id=Introduction-to-Machine-Learning -> Status: 200, Size: 7874 bytes
[info] [1/8] |- -> Status: 404, Size: 274 bytes
[info] [7/8] /about.php -> Status: 200, Size: 7636 bytes
[info] [4/8] /post.php?id=ScriptKiddie -> Status: 200, Size: 8268 bytes
[info] [2/8] /post.php?id=EternalBlue -> Status: 200, Size: 7600 bytes
[info] [6/8] /post.php?id=The-Importance-of-Cybersecurity -> Status: 200, Size: 7986 bytes
[info] [8/8] /contact.php -> Status: 200, Size: 6521 bytes
[info] === Batch Request Summary ===
[info] Total: 8, Success: 8, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3885346707.txt
[info] === Batch HTTP Request Results ===
Total Requests: 8
Successful: 8
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /post.php?id=ScriptKiddie-v2
Status: 200
Size: 8652 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:40:08 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 8633


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Script Kiddie Strikes Back: But Not for Long!</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Script Kiddie Strikes Back: But Not for Long!                </h1>
                <p class="lead mb-3">
                    Another chapter in the ongoing saga of thwarting cyber nuisances, complete with an upgrade in our digital armor.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <img style="max-height: 600px;" src="static/images/script_kiddie-v2.jpg" class="img-fluid mb-4">
    <p>
        Just when we thought the digital waters were calm, another script kiddie tried their luck. Armed with nothing but misguided confidence and a freshly downloaded hacking toolkit, they aimed at the gates of our digital kingdom. But fear not, for their efforts were thwarted by our latest and greatest defenses.
    </p>
    <h2>The Attack</h2>
    <p>
        Picture it: a peaceful evening disrupted by alerts and logs flashing with the tell-tale signs of an amateur intrusion. This time, our would-be hacker, let's call them "ByteBandit404," attempted a more sophisticated attack vector than our previous visitor.
    </p>
    <p>
        ByteBandit404 thought they had found the Achilles' heel of our system with a SQL injection attempt. Little did they know, we've layered our security with the top SQL injection prevention techniques available on the cyber market.
    </p>
    <h2>The Defense</h2>
    <p>
        In response to the frequent attempts by these digital miscreants, I've implemented a fortress of cybersecurity measures. Here’s a breakdown:
        <ul>
            <li><strong>Enhanced Input Sanitization:</strong> Every piece of data entering our servers is now cleaned, scrubbed, and sanitized. Think of it as a digital car wash, but for code.</li>
            <li><strong>Real-time Threat Detection:</strong> With AI-driven surveillance, we spot and stop threats before they even fully form their malicious plans.</li>
            <li><strong>Automated Responses:</strong> When ByteBandit404 tried their attack, our system didn't just block them; it learned from the attempt, adapting to ensure that particular trick never works again.</li>
        </ul>
    </p>
    <h2>Illustrating Our Defense</h2>
    <p>
        To give you a clearer picture, let's visualize our defenses:
    </p>
    <img style="max-height: 600px;" src="static/images/ScriptKiddie-v2.webp" alt="Cybersecurity Shield Diagram" class="img-fluid mb-4">
    <p>
        This diagram shows the multi-layered approach we use to guard against attacks. 
    </p>
    <p>
        Here’s another image capturing the moment our defenses caught ByteBandit404 in the act:
    </p>
    <img style="max-height: 600px;" src="static/images/ScriptKiddie-v2-2.webp" alt="Baffled Hacker Illustration" class="img-fluid mb-4">
    <p>
        Notice the confusion and utter disbelief on their digital face as our systems lock them out.
    </p>
    <h2>A Secure Future</h2>
    <p>
        As Encoder64, my commitment to maintaining the integrity and security of our digital domains has never been stronger. Let this be a message to all potential intruders: Our defenses evolve faster than your attack methods. Your efforts are futile here.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>

--- Request #3 ---
Path: /post.php?id=Introduction-to-Machine-Learning
Status: 200
Size: 7874 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:40:08 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7874


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Introduction to Machine Learning</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Introduction to Machine Learning                </h1>
                <p class="lead mb-3">
                    Exploring the basics of machine learning and its applications.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <h1>Introduction to Machine Learning</h1>
    <img style="max-height: 600px;" src="static/images/ML.webp"  class="img-fluid mb-4">
    <p>
        Machine Learning (ML) is a fascinating subset of artificial technology that empowers software applications to predict outcomes more accurately without direct human input. ML algorithms analyze historical data to forecast new results, continually learning and adapting.
    </password>
    <p>
        Recommendation systems are a prime example of machine learning applications. Major companies like Netflix and Amazon implement ML to tailor their services to individual tastes based on user history.
    </p>

    <h2>Core Components of Machine Learning</h2>
    <p>
        The core of machine learning involves supervised, unsupervised, and reinforcement learning:
        <ul>
            <li><strong>Supervised Learning:</strong> The model is trained on labeled data, learning to predict outputs from inputs.</li>
            <li><strong>Unsupervised Learning:</strong> The model identifies patterns and relationships in datasets without any labels.</li>
            <li><strong>Reinforcement Learning:</strong> Models learn to make decisions by receiving rewards for successful actions.</li>
        </ul>
    </p>
    <img style="max-height: 600px;" src="static/images/ML-2.webp"  class="img-fluid mb-4">

    <h2>Practical Applications</h2>
    <p>
        Beyond recommendations, ML has transformative applications across many sectors:
        <ul>
            <li><strong>Healthcare:</strong> From diagnosing diseases faster to predicting patient outcomes, ML is revolutionizing medicine.</li>
            <li><strong>Finance:</strong> ML drives algorithms for real-time fraud detection, risk assessment, and automated trading.</li>
            <li><strong>Autonomous Vehicles:</strong> Self-driving cars use ML to navigate safely by interpreting sensor data in real time.</li>
        </ul>
    </p>

    <h2>Future Prospects</h2>
    <p>
        As ML technology evolves, its potential applications seem limitless, promising even greater integration into daily life and various industries.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>

--- Request #1 ---
Path: |-
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 07:40:08 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32798</address>
</body></html>


--- Request #7 ---
Path: /about.php
Status: 200
Size: 7636 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:40:08 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7636

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | About</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">About me!</h1>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <div class="col-md-8">
                <div class="container mt-5">
                    <h1>Meet Encoder64: Master of Digital Realms</h1>
                    <p>
                        In the shadows of the digital world, there exists a figure both revered and feared. Known only as Encoder64, this enigmatic entity commands the cyber landscape with unparalleled skill. With a knack for breaking through digital barriers that seem impregnable to most, Encoder64 has shaped the contours of cyber security and ethical hacking.
                    </p>

                    <h2>The Myth, The Legend</h2>
                    <p>
                        Encoder64's journey began in the early days of internet exploration. Known for utilizing advanced encryption techniques and sophisticated algorithms, Encoder64 can infiltrate seemingly secure networks with the grace of a digital phantom. This mystic skill set not only showcases an extraordinary proficiency in programming but also an inventive approach to problem-solving in the cybernetic world.
                    </p>

                    <h2>Philosophy of a Hacker</h2>
                    <p>
                        Far from the nefarious deeds often associated with hackers, Encoder64 operates under a strict code of ethics, advocating for transparency and privacy. This philosophy is driven by a belief that information should be free and that privacy is a fundamental right, not a privilege.
                    </p>

                    <h2>Techniques and Triumphs</h2>
                    <p>
                        Encoder64 is a master of both offensive and defensive cyber strategies. From deploying intricate DDoS defenses to unmasking vulnerabilities in popular software, Encoder64's exploits are a testament to their deep understanding of the digital domain. Their work has prevented numerous cyber attacks, saving countless data from potential exploitation.
                    </p>

                    <h2>Legacy and Future</h2>
                    <p>
                        As digital landscapes evolve, so too does the legend of Encoder64. Constantly adapting and learning, Encoder64 remains at the forefront of cybersecurity discussions, inspiring both fear and admiration. Their ongoing mission: to challenge the status quo and push the boundaries of what is possible in cybersecurity.
                    </p>
                </div>
            </div>
            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>


--- Request #4 ---
Path: /post.php?id=ScriptKiddie
Status: 200
Size: 8268 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:40:08 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 8249


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | How a Script Kiddie Tried to Hack the Unhackable</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    How a Script Kiddie Tried to Hack the Unhackable                </h1>
                <p class="lead mb-3">
                    A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <img style="max-height: 600px;" src="static/images/script_kiddie.jpg"  class="img-fluid mb-4">
    <p>
        In the vast, echoing chambers of the internet, there lurks a variety of creatures. Today, let's talk about one of the lesser, yet noisily annoying entities: the script kiddie. Oh, and not just any kiddie—a wannabe cyberpunk who thought they could tango with Encoder64 using a textbook LFI trick. Cute, right?
    </p>
    <h2>The Myth, The Legend</h2>
    <p>
        As many of you know, my journey in the cyber realm is paved with the shattered dreams of those who dared to challenge my digital fortress. It's not just about the skills, but the sheer audacity to think outside the box—something our little intruder sorely lacks.
    </p>
    <h2>Script Kiddie's Folly</h2>
    <p>
        Let's set the scene: a quiet night, the hum of server fans filling the air, and then, a blip. A laughable attempt to exploit a well-documented LFI vulnerability. For those in the know, LFI lets you include files on a server through the web browser. It's like trying to sneak into a dragon's lair wearing a suit made of steaks. But alas, this dragon bites back.
    </p>
    <p>
        Our intrepid hacker, let's call them "PwnZilla123," decided it was their moment to shine by dropping a URL parameter straight out of a "Hacking 101" YouTube tutorial. Unfortunately for PwnZilla123, not only does my site run on a fortress of custom-coded security, it also snickers at such pedestrian moves.
    </p>
    <h2>Philosophy of a Hacker</h2>
    <p>
        While I craft digital shields and wield binary swords, I also preach and practice the ethical creed. My battlefield is strewn with the fallen scripts and broken codes of those who oppose the sanctity of the internet, yet I stand not as a destroyer, but as a protector.
    </p>
    <h2>Lessons Learned?</h2>
    <p>
        What can we learn from PwnZilla123's misadventure? First, if you aim at kings, you best not miss. Second, real hacking isn't something you can learn from an online crash course or get with a tool you downloaded from some shady corner of the internet.
    </p>
    <h2>Legacy and Future</h2>
    <p>
        As I continue my watch over our digital domains, let this be a lesson to all script kiddies: Encoder64 is watching, always watching. And to the rest of my fellow netizens, sleep soundly. For every PwnZilla123, there's an Encoder64, guarding the gates, one hack at a time.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>

--- Request #2 ---
Path: /post.php?id=EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:40:08 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7600


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | EternalBlue: Understanding the Exploit</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    EternalBlue: Understanding the Exploit                </h1>
                <p class="lead mb-3">
                    Understanding the Exploit                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <img style="max-height: 600px;" src="static/images/EternalBlue.webp" class="img-fluid mb-4">
    
    <h2>Introduction to EternalBlue</h2>
    <p>
        EternalBlue is a cyberattack exploit developed by the U.S. National Security Agency (NSA). It targets a vulnerability in Microsoft's implementation of the Server Message Block (SMB) protocol. This exploit became widely known when it was leaked by a group called the Shadow Brokers in April 2017.
    </p>

    <h2>Technical Overview</h2>
    <p>
        The exploit takes advantage of a vulnerability in Windows systems in the SMBv1 server (MS17-010). By sending specially crafted packets, it is able to execute arbitrary code on the target machine, allowing full access. This is typically the first step in a multi-layered attack strategy that includes deploying ransomware or other malicious payloads.
    </p>
    <img style="max-height: 600px;" src="static/images/EternalBlue-3.webp" class="img-fluid mb-4">

    <h2>Impact on Global Cybersecurity</h2>
    <p>
        After the leak, EternalBlue was used to launch extensive cyberattacks, including the infamous WannaCry ransomware attack in May 2017. This attack affected over 200,000 computers across 150 countries, with total damages ranging into the billions of dollars. The exploit's ability to spread within networks without user interaction makes it particularly dangerous and effective as a tool for rapid dissemination of malware.
    </p>
    <img style="max-height: 600px;" src="static/images/EternalBlue-2.webp" class="img-fluid mb-4">

    <h2>Legacy and Continued Relevance</h2>
    <p>
        Despite patches being released by Microsoft, many unpatched systems are still vulnerable to EternalBlue, and it remains in use by cybercriminals. The legacy of EternalBlue highlights the importance of regular system updates and the potential dangers of stockpiling cyber weapons.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>

--- Request #6 ---
Path: /post.php?id=The-Importance-of-Cybersecurity
Status: 200
Size: 7986 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:40:08 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7986


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | The Importance of Cybersecurity</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    The Importance of Cybersecurity                </h1>
                <p class="lead mb-3">
                    Understanding the critical nature of protecting digital information.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <h1>The Importance of Cybersecurity</h1>
    <img style="max-height: 600px;" src="static/images/Cybersecurity.webp"  class="img-fluid mb-4">
    <p>
        Cybersecurity involves protecting computer systems and networks from the theft of or damage to their hardware, software, or electronic data, as well as from the disruption or misdirection of the services they provide. It's crucial for the protection of data in all forms.
    </p>
    <p>
        With the increasing amount of data breaches and cyber attacks, the importance of cybersecurity continues to grow. Effective cybersecurity reduces the risk of cyber attacks and protects organizations and individuals from the unauthorized exploitation of systems, networks, and technologies.
    </p>

    <h2>Key Components of Cybersecurity</h2>
    <p>
        To maintain strong cybersecurity, several key components must be actively managed:
        <ul>
            <li><strong>Network Security:</strong> Protecting network traffic by controlling incoming and outgoing connections to prevent threats from entering or spreading within the network.</li>
            <li><strong>Application Security:</strong> Securing applications by designing, implementing, and testing secure application software.</li>
            <li><strong>Endpoint Security:</strong> Protecting endpoints, such as computers and mobile devices, from risks posed by remote access.</li>
            <li><strong>Data Security:</strong> Protecting data integrity, confidentiality, and availability.</li>
        </ul>
    </p>
    <img style="max-height: 600px;" src="static/images/Cybersecurity-2.webp"  class="img-fluid mb-4">

    <h2>Emerging Threats and Solutions</h2>
    <p>
        As technology evolves, so do the types of attacks that threaten cybersecurity. Emerging threats require innovative solutions such as artificial intelligence and machine learning to predict, detect, and respond to incidents more efficiently.
    </p>

    <h2>Importance of Cybersecurity Awareness</h2>
    <p>
        Human error remains a leading cause of security breaches. Regular training and awareness programs are essential to educate employees about common cyber threats like phishing and ransomware, and to encourage secure practices.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
        
... (output truncated at 50000 bytes, see full results in saved file)
[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /post.php?id=ScriptKiddie-v2                       200      8652      
[info] 3      /post.php?id=Introduction-to-Machine-Learning      200      7874      
[info] 1      |-                                                 404      274       
[info] 7      /about.php                                         200      7636      
[info] 4      /post.php?id=ScriptKiddie                          200      8268      
[info] 2      /post.php?id=EternalBlue                           200      7600      
[info] 6      /post.php?id=The-Importance-of-Cybersecurity       200      7986      
[info] 8      /contact.php                                       200      6521      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
