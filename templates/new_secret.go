package templates

var NewSecret = `
<h2>Secret created</h2>
<div class="text-contents">
    <label for="secret-url">Secret URL</label>
    <input id="secret-url" type="text" value="{{.URL}}" readonly />
</div>
<div class="dates">
    <p id="secret-creation-date">Created at {{.CreatedAt}}</p>
</div>
<div class="dates">
    <p id="secret-expiration-date">Expires at {{.ExpiredAt}}</p>
</div>
<div class="buttons">
    <button id="secret-burn-button" type="submit">Burn secret</button>
</div>
`
