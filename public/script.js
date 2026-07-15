console.log("The script file has successfully loaded!");

const searchBtn = document.getElementById('search-btn');
const filmInput = document.getElementById('film-input');

searchBtn.addEventListener('click', async () => {
    console.log("Search button was clicked!");
    const filmName = filmInput.value;

    if (!filmName) {
        alert("Please enter a movie title!");
        return;
    }

    try {
        console.log(`Attempting to send '${filmName}' to the backend...`);
        const response = await fetch(`/api/search?title=${encodeURIComponent(filmName)}`);
        
        const data = await response.json();
        console.log("Success! Backend responded:", data);
        alert(data.message); 

    } catch (error) {
        console.error("The fetch request failed:", error);
    }
});