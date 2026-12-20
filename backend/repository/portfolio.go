package repository

import "portfolio/models"

// Portfolio content is kept here until a database is actually needed.
func Profile() models.Profile {
	return models.Profile{
		Name:         "Mahin Qureshi",
		FirstName:    "Mahin",
		LastName:     "Qureshi",
		Role:         "Backend Developer",
		Roles:        []string{"Backend Developer", "Golang Developer"},
		Description:  "Backend developer with 2+ years of experience building scalable REST APIs using Go and Django REST Framework, optimizing SQL databases, and developing secure, reliable backend systems.",
		Availability: "Backend developer",
		Location:     "Based in Jaipur, India",
		Email:        "qureshimahin905@gmail.com",
		Resume:       "Mahin-Qureshi-Resume.pdf",
		Highlights: []models.Metric{
			{Value: "2+ years", Label: "Backend experience"},
			{Value: "Go", Label: "Backend engineering"},
			{Value: "Python", Label: "Django & DRF"},
			{Value: "B.Tech", Label: "Computer Science & Engineering"},
		},
	}
}

func SocialLinks() []models.SocialLink {
	return []models.SocialLink{
		{Name: "GitHub", URL: "https://github.com/mahinqureshidev"},
		{Name: "LinkedIn", URL: "https://www.linkedin.com/in/mahin-qureshi-932b07237/"},
	}
}

func Skills() []models.Skill {
	return []models.Skill{
		{Name: "Go", Category: "Backend development", Symbol: "Go"},
		{Name: "Python", Category: "Backend & automation", Symbol: "Py"},
		{Name: "Django REST Framework", Category: "Backend framework", Symbol: "DRF"},
		{Name: "Java", Category: "Programming", Symbol: "J"},
		{Name: "SQL", Category: "Database", Symbol: "SQL"},
		{Name: "REST APIs", Category: "API development", Symbol: "API"},
		{Name: "JWT / OAuth", Category: "Authentication", Symbol: "JWT"},
		{Name: "WebSockets", Category: "Real-time communication", Symbol: "WS"},
		{Name: "AWS EC2", Category: "Cloud platform", Symbol: "AWS"},
		{Name: "Git & GitHub", Category: "Version control", Symbol: "Git"},
		{Name: "Postman", Category: "API testing", Symbol: "PM"},
		{Name: "Salesforce", Category: "Administration", Symbol: "SF"},
		{Name: "Object-Oriented Programming", Category: "Core engineering", Symbol: "OOP"},
		{Name: "Data Structures & Algorithms", Category: "Core engineering", Symbol: "DSA"},
	}
}

func Experience() models.Experience {
	return models.Experience{
		Company: "Evozone Technolabs Pvt. Ltd. · Jaipur",
		Role:    "Software Engineer",
		Start:   "March 2026",
		Period:  "March 2026 – Present",
		About: []string{
			"I am a backend developer with over two years of experience building scalable applications and REST APIs using Go, Django REST Framework, MySQL, and SQL Server.",
			"My experience includes database design and query optimization, JWT authentication, WebSocket integration, and performance tuning. I also have a strong foundation in object-oriented programming, data structures and algorithms.",
		},
		Responsibilities: []string{
			"Develop and maintain scalable backend applications using Golang.",
			"Design and implement high-performance RESTful APIs for sports.",
			"Optimize database queries and backend processes for performance and reliability.",
			"Perform API testing, debugging and performance analysis with Postman and SQL tools.",
			"Contribute to backend architecture and database design discussions.",
		},
		History: []models.Job{
			{
				Company: "PADMANABH Innovations · Jaipur",
				Role:    "Backend Developer & SME",
				Period:  "May 2024 – Dec 2025",
				Responsibilities: []string{
					"Developed scalable RESTful APIs and backend solutions using Python, Django, and Django REST Framework.",
					"Implemented JWT authentication and role-based access control (RBAC) for secure access management.",
					"Built group chat and live location tracking features using Django Channels and WebSockets.",
					"Integrated the Stripe API and developed payroll, attendance (WFH/WFO), and leave management workflows.",
					"Performed API testing and debugging using Postman and prepared technical documentation and implementation guides.",
				},
			},
		},
		Education: []string{
			"B.Tech – Computer Science & Engineering · Arya College of Engineering, Jaipur (Rajasthan Technical University) · 2020–2024",
			"Senior Secondary Education – Rajasthan Board of Secondary Education · 2020",
		},
		Certifications: []string{
			"Data Structures & Algorithms – Offline Workshop",
			"Salesforce Development Training – AU Foundation · March 2024",
			"Application Development Using Flutter – Learn and Build Program · September 2023",
			"Android Development using Kotlin & XML – Internshala · October 2022",
		},
	}
}

func Expertise() []models.Expertise {
	return []models.Expertise{
		{Icon: "code", Title: "Backend development", Description: "Building maintainable Go and Python applications and designing scalable RESTful APIs with clear business logic, validation, and integrations."},
		{Icon: "db", Title: "Database optimization", Description: "Database design, SQL query optimization, data processing and performance troubleshooting with MySQL and SQL Server."},
		{Icon: "shield", Title: "API Quality & Security", Description: "Input validation, parameterized queries, testing, and bug fixes."},
		{Icon: "cloud", Title: "Cloud & Deployment", Description: "Containerized applications, Linux setup, and deployment support."},
		{Icon: "git", Title: "Real-time integrations", Description: "WebSocket-based notifications, payment integration and reliable backend application workflows."},
	}
}

func ContactTypes() []string {
	types := []string{"Full-time opportunity", "Recruiter introduction", "Technical discussion", "Other"}
	for _, expertise := range Expertise() {
		types = append(types, expertise.Title)
	}
	return types
}
