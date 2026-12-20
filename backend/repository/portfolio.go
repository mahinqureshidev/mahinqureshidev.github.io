package repository

import "portfolio/models"

// Portfolio content is kept here until a database is actually needed.
func Profile() models.Profile {
	return models.Profile{
		Name: "Mahin Qureshi",
		FirstName: "Mahin",
		LastName: "Qureshi",
		Role: "Backend Developer",
		Roles: []string{"Backend Developer", "Golang Developer", "Python Backend Developer", "REST API Developer"},
		Description: "Backend developer with 2+ years of experience building scalable REST APIs using Go and Django REST Framework, optimizing SQL databases, and developing secure, reliable backend systems.",
		Availability: "Backend developer · Go & Python",
		Location: "Based in Jaipur, India",
		Email: "qureshimahin905@gmail.com",
		Resume: "Mahin-Qureshi-Resume.pdf",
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
		{Name: "MySQL", Category: "Database", Symbol: "SQL"},
		{Name: "SQL Server", Category: "Database", Symbol: "MS"},
		{Name: "REST APIs", Category: "API development", Symbol: "API"},
		{Name: "JWT / OAuth", Category: "Authentication", Symbol: "JWT"},
		{Name: "WebSockets", Category: "Real-time communication", Symbol: "WS"},
		{Name: "RBAC", Category: "Access control", Symbol: "RB"},
		{Name: "Microsoft Azure", Category: "Cloud platform", Symbol: "AZ"},
		{Name: "Git & GitHub", Category: "Version control", Symbol: "Git"},
		{Name: "Postman", Category: "API testing", Symbol: "PM"},
		{Name: "Salesforce", Category: "Administration", Symbol: "SF"},
		{Name: "OOP & DSA", Category: "Core engineering", Symbol: "DSA"},
	}
}

func Experience() models.Experience {
	return models.Experience{
		Company: "Evozone Technolabs Pvt. Ltd. · Jaipur",
		Role: "Software Engineer",
		Start: "March 2026",
		Period: "March 2026 – Present",
		About: []string{
			"I am a backend developer based in Jaipur, India, with over two years of experience in Go, Python, Django REST Framework, REST APIs, MySQL and SQL Server.",
			"My work spans backend API development, database design and query optimization, JWT authentication, WebSocket integration and performance tuning. I also have experience with automation, database-driven AI and IoT applications, and mentoring junior developers.",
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
				Role: "Python Backend Developer & SME",
				Period: "May 2024 – Dec 2026",
				Responsibilities: []string{
					"Developed backend applications and automation solutions with Python and Django.",
					"Built database-driven systems for AI and IoT applications and maintained REST APIs.",
					"Implemented data validation, transformation and processing pipelines.",
					"Mentored students and junior developers in Python and robotics tools.",
					"Prepared technical documentation and project implementation guides.",
				},
			},
		},
		Education: []string{
			"B.Tech – Computer Science & Engineering · Arya College of Engineering, Jaipur (Rajasthan Technical University) · 2020–2024",
			"Rajasthan Board of Secondary Education · 2020",
			"Rajasthan Board of Secondary Education · 2018",
		},
		Certifications: []string{
			"Data Structures & Algorithms (C++) – Offline Workshop",
			"Salesforce Development Training – AU Foundation · March 2024",
			"Application Development Using Flutter – Learn and Build Program · September 2023",
			"Android Development using Kotlin & XML – Internshala · October 2022",
		},
	}
}

func Expertise() []models.Expertise {
	return []models.Expertise{
		{Icon: "code", Title: "Backend development", Description: "Maintainable Go and Python applications with clear business logic and scalable backend architecture."},
		{Icon: "api", Title: "REST API development", Description: "Designing and maintaining RESTful APIs with Go and Django REST Framework, validation and integrations."},
		{Icon: "db", Title: "Database optimization", Description: "Database design, SQL query optimization, data processing and performance troubleshooting with MySQL and SQL Server."},
		{Icon: "cloud", Title: "Automation & data processing", Description: "Python automation solutions, data validation and transformation pipelines for database-driven applications."},
		{Icon: "shield", Title: "API security", Description: "JWT and OAuth authentication, role-based access control, API security and testing."},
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
