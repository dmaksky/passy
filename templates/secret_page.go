package templates

var SecretPage = `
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
            <section id="secret-reveal">
                <h2>Reveal secret</h2>
                    <form
                        id="secret-reveal-form"
                        hx-post="/secret/{{.Token}}/reveal"
                        hx-target="#secret-reveal"
                        hx-swap="innerHTML"
                    >
                        <p>This secret can only be revealed once. Continue when you're ready.</p>
                        <div class="buttons">
                            <button id="secret-reveal-button" type="submit">Reveal secret</button>
                        </div>
                    </form>
            </section>
        </main>
    </body>
</html>
`
