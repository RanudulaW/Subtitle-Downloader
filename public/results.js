const urlParams = new URLSearchParams(window.location.search);
const filmTitle = urlParams.get('title');

const titleElement = document.getElementById('search-title');
const linksBox = document.getElementById('movie-links-box');

if (filmTitle) {
    titleElement.textContent = `Results for: "${filmTitle}"`;
    fetchAndDisplayMovies(filmTitle);
} else {
    titleElement.textContent = "No movie was searched.";
}

async function fetchAndDisplayMovies(title) {
    try {
        const response = await fetch(`/api/search?title=${encodeURIComponent(title)}`);
        
        // The API actually returns JSON, so we parse it as a JSON object!
        const data = await response.json();
        
        // Clear the loading message
        linksBox.innerHTML = "";

        // Check if we have posts
        if (data.posts && data.posts.length > 0) {
            // Loop through each movie in the JSON array
            data.posts.forEach(movie => {
                // Build the HTML for a single movie card
                const movieCard = document.createElement('div');
                movieCard.className = 'movie-card';
                
                // Note: Using a placeholder image since the JSON doesn't provide one
                movieCard.innerHTML = `
                    <div class="movie-thumb">
                        <img src="https://via.placeholder.com/120x80?text=No+Image" alt="${movie.title}">
                    </div>
                    <div class="movie-info">
                        <h3 class="movie-title">${movie.title}</h3>
                        <div class="movie-tags">
                            <span class="tag tag-dl">DL</span>
                            <span class="tag tag-hc">HC</span>
                            <span class="tag tag-wt">WT</span>
                            <span class="tag tag-fb">FB</span>
                            <span class="tag tag-zm">ZM</span>
                        </div>
                        <div class="movie-time">
                            🕒 1 day ago
                        </div>
                    </div>
                `;
                
                // Add the card to our container
                linksBox.appendChild(movieCard);
            });
        } else {
            linksBox.innerHTML = "<p>No movies found.</p>";
        }

    } catch (error) {
        console.error("Failed to load movie data:", error);
        linksBox.innerHTML = "<p>Sorry, an error occurred while fetching the data.</p>";
    }
}