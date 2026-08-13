console.log("The script file has successfully loaded!");

const searchBtn = document.getElementById('search-btn');
const filmInput = document.getElementById('film-input');

// Notice we removed 'async' here because we are no longer using 'await fetch()'
searchBtn.addEventListener('click', () => {
    console.log("Search button was clicked!");
    const filmName = filmInput.value;

    if (!filmName) {
        alert("Please enter a movie title!");
        return;
    }

    console.log(`Redirecting to results page for '${filmName}'...`);
    
    // Instead of fetching the data here, we redirect the browser to our new page.
    // We attach the film name to the end of the URL (e.g., results.html?title=Avatar)
    window.location.href = `results.html?title=${encodeURIComponent(filmName)}`;
});