package templates

var RevealedSecret = `
<h2>Secret revealed</h2>
<div class="text-contents">
    <label for="secret-content">Secret</label>
    <textarea
        id="secret-content"
        name="content"
        readonly
    >{{ .Content }}</textarea>
</div>
`
