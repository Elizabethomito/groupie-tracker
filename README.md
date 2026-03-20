**Groupie Tracker**

Groupie Tracker is a web application that allows users to explore information about music artists and bands, including their members, first album release, creation date, and concert locations.

The project focuses on backend development using Go, data handling from an external API, and rendering dynamic content using HTML templates.

***Features***

Search artists by:

- Name

- Band members

Filter artists by:

- Creation date (formation year)

- First album release date

- Number of members

- Concert locations

Artist details page:

Band image

Members

First album

Concert locations & dates

 Error handling:

404 (Page not found)

400 (Bad request)

500 (Internal server error)

Tech Stack

Backend: Go (Golang)

Frontend: HTML, CSS

Templating: Go html/template

API: Groupie Tracker API

***Project Structure***
groupie-tracker/

│

├── backend/

│   ├── main.go          # Entry point (starts the server)

│   ├── handlers.go      # Handles all HTTP requests (routes logic)

│   ├── models.go        # Data structures (Artist, Relations, etc.)

│   └── fetch.go         # Fetches data from API

│

├── frontend/

│   ├── templates/

│   │   ├── index.html   # Home page (list of artists)

│   │   ├── artist.html  # Artist details page

│   │   └── error.html   # Error pages

│   │

│   └── static/

│       └── css/

│           └── style.css

│

└── README.md


Installation & Setup

1. Clone the repository

git clone https://github.com/your-username/groupie-tracker.git

cd groupie-tracker

2. Run the server

go run ./backend

3. Open in browser

http://localhost:8080

**How It Works**

The backend fetches artist data from the API.

Data is stored in memory (appData).

Handlers process user requests (search & filters).

Templates render dynamic pages based on results.
