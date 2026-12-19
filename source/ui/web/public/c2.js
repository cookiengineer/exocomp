(async () => {

	const sections = ["status", "implants", "tasks", "listeners", "persistence", "audit"];

	const load = async () => {

		try {

			const response = await fetch("/api/session/c2");
			const data = await response.json();

			for (const section of sections) {

				const element = document.getElementById("c2-" + section);

				if (element) {
					element.textContent = JSON.stringify(data[section] ?? [], null, 2);
				}

			}

		} catch (error) {

			for (const section of sections) {

				const element = document.getElementById("c2-" + section);

				if (element) {
					element.textContent = "C2 daemon is not available.";
				}

			}

		}

	};

	await load();
	setInterval(load, 5000);

})();
