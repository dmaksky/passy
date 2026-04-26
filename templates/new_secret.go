package templates

var NewSecret = `
<section id="new-secret">
    <h2>Secret created</h2>
    <div class="text-contents">
        <p id="secret-url">Url: {{.URL}}</p>
    </div>
    <div class="dates">
        <p id="secret-creation-date">Expired at {{.CreatedAt}}</p>
    </div>
    <div class="dates">
        <p id="secret-expiration-date">Expired at {{.ExpiredAt}}</p>
    </div>
    <div class="buttons">
        <button id="secret-burn-button" type="submit">Burn secret</button>
    </div>
</section>
`
