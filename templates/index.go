package templates

var Index = `
<!doctype html>
<html lang="en">
    <head>
        <meta charset="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <title>passy</title>
        <link href="/static/style.css" rel="stylesheet" />
        <script src="https://cdn.jsdelivr.net/npm/htmx.org@2.0.10/dist/htmx.min.js" integrity="sha384-H5SrcfygHmAuTDZphMHqBJLc3FhssKjG7w/CeCpFReSfwBWDTKpkzPP8c+cLsK+V" crossorigin="anonymous"></script>
    </head>
    <body>
        <header>
            <h1>Passy</h1>
            <p>One-time secret service</p>
        </header>
        <main>
            <section id="secret-creation">
                <h2>Create secret</h2>
                <form
                    id="secret-creation-form"
                    hx-post="/secret"
                    hx-target="#secret-creation"
                    hx-swap="innerHTML"
                >
                    <div class="text-contents">
                        <label for="secret-content">Secret</label>
                        <textarea
                            id="secret-content"
                            name="content"
                            placeholder="Enter your secret here..."
                            required
                        ></textarea>
                    </div>
                    <div class="options">
                        <label for="secret-ttl">Expiration time</label>
                        <select id="secret-ttl" name="ttl" required>
                            <option value="" selected disabled>Select duration</option>
                            <option value="60">Expires in 1 minute</option>
                            <option value="300">Expires in 5 minutes</option>
                            <option value="1800">Expires in 30 minutes</option>
                            <option value="3600">Expires in 1 hour</option>
                            <option value="14400">Expires in 4 hours</option>
                            <option value="43200">Expires in 12 hours</option>
                            <option value="86400">Expires in 1 day</option>
                            <option value="259200">Expires in 3 days</option>
                            <option value="604800">Expires in 7 days</option>
                            <option value="1209600">Expires in 14 days</option>
                            <option value="2592000">Expires in 30 days</option>
                        </select>
                    </div>
                    <div class="buttons">
                        <button id="secret-creation-button" type="submit">Create secret</button>
                    </div>
                </form>
            </section>
        </main>
    </body>
</html>
`
