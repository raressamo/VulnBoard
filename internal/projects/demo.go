package projects

var demoProjects = []demoProject{
	{
		owner: "ioana@vulnboard.test", category: "Aplicații web", name: "Rezervări Online", testURL: "https://rezervari.example.com",
		description: "Aplicație pentru rezervarea sălilor de curs și a laboratoarelor. Fiecare utilizator își vede și își modifică propriile rezervări.", closed: false,
		rules: "Se testează rezervările și contul personal. Folosește conturile demo afișate pe pagina de login. Nu trimite cereri în masă.", publishedDaysAgo: 2, startsInDays: -1, endsInDays: 30,
	},
	{
		owner: "ioana@vulnboard.test", category: "API-uri", name: "API Bibliotecă", testURL: "https://biblioteca.example.com/api",
		description: "API REST pentru împrumutul cărților: căutare, rezervare și istoricul fiecărui cititor.", closed: false,
		rules: "Se testează autentificarea și accesul la istoricul altor cititori. Limita este de 60 de cereri pe minut.", publishedDaysAgo: 4, startsInDays: -3, endsInDays: 25,
	},
	{
		owner: "andrei@vulnboard.test", category: "Aplicații web", name: "Magazin de Plante", testURL: "https://plante.example.com",
		description: "Magazin online cu coș de cumpărături, comenzi și recenzii pentru produse.", closed: false,
		rules: "Plățile sunt simulate. Se testează coșul, reducerile și recenziile. Nu modifica produsele altor testeri.", publishedDaysAgo: 6, startsInDays: -5, endsInDays: 20,
	},
	{
		owner: "ioana@vulnboard.test", category: "Aplicații mobile", name: "Jurnal de Antrenament", testURL: "https://antrenament.example.com",
		description: "Aplicație mobilă cu sincronizare în cloud pentru antrenamente și obiective săptămânale.", closed: false,
		rules: "Se testează API-ul de sincronizare și partajarea jurnalului. Aplicația se descarcă de pe pagina de test.", publishedDaysAgo: 9, startsInDays: -8, endsInDays: 14,
	},
	{
		owner: "andrei@vulnboard.test", category: "Infrastructură", name: "Panou de Monitorizare", testURL: "https://monitorizare.example.com",
		description: "Panou intern care afișează starea serverelor și trimite alerte pe email.", closed: true,
		rules: "Se testează doar panoul web, nu și serverele monitorizate. Scanările automate nu sunt permise.", publishedDaysAgo: 11, startsInDays: -10, endsInDays: 10,
	},
	{
		owner: "ioana@vulnboard.test", category: "Aplicații web", name: "Catalog de Note", testURL: "https://note.example.com",
		description: "Platformă pentru profesori și studenți, cu note, absențe și notificări.", closed: false,
		rules: "Se testează separarea rolurilor de profesor și student. Datele sunt fictive și se refac în fiecare noapte.", publishedDaysAgo: 15, startsInDays: -14, endsInDays: 16,
	},
	{
		owner: "andrei@vulnboard.test", category: "API-uri", name: "Serviciu de Scurtare Linkuri", testURL: "https://linkuri.example.com",
		description: "Serviciu care generează linkuri scurte și statistici despre accesări.", closed: false,
		rules: "Se testează validarea adreselor și accesul la statistici. Nu folosi linkuri către site-uri reale periculoase.", publishedDaysAgo: 18, startsInDays: -17, endsInDays: 12,
	},
	{
		owner: "ioana@vulnboard.test", category: "Aplicații mobile", name: "Bilete de Transport", testURL: "https://bilete.example.com",
		description: "Aplicație pentru cumpărarea și validarea biletelor de autobuz.", closed: false,
		rules: "Se testează validarea biletelor și reutilizarea lor. Plățile folosesc carduri de test.", publishedDaysAgo: 22, startsInDays: -21, endsInDays: 9,
	},
	{
		owner: "ioana@vulnboard.test", category: "Infrastructură", name: "Stocare de Fișiere", testURL: "https://fisiere.example.com",
		description: "Serviciu de încărcare și partajare a documentelor prin linkuri cu expirare.", closed: false,
		rules: "Se testează permisiunile și expirarea linkurilor. Fișierele încărcate pot avea maximum 5 MB.", publishedDaysAgo: 27, startsInDays: -26, endsInDays: 5,
	},
	{
		owner: "andrei@vulnboard.test", category: "Aplicații web", name: "Forum de Rețete", testURL: "https://retete.example.com",
		description: "Comunitate în care membrii publică rețete și comentarii.", closed: true,
		rules: "Se testează comentariile, căutarea și editarea profilului. Perioada de testare s-a încheiat.", publishedDaysAgo: 45, startsInDays: -44, endsInDays: -10,
	},
	{
		owner: "ioana@vulnboard.test", category: "API-uri", name: "Convertor Valutar", testURL: "https://valutar.example.com/api",
		description: "API care oferă cursuri valutare simulate și istoricul conversiilor.", closed: false,
		rules: "Se testează cheile de acces și istoricul conversiilor. Cursurile nu sunt reale.", publishedDaysAgo: 1, startsInDays: 5, endsInDays: 40,
	},
	{
		owner: "andrei@vulnboard.test", category: "Aplicații mobile", name: "Agenda Medicală", testURL: "https://agenda.example.com",
		description: "Aplicație pentru programări la cabinet, cu notificări și fișe fictive.", closed: true,
		rules: "Se testează accesul la programările altor pacienți fictivi. Raportează imediat orice date care par reale.", publishedDaysAgo: 33, startsInDays: -32, endsInDays: 8,
	},
}
