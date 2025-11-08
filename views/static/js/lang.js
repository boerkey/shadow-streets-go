const translations = {
    en: {
        appTitle: "Shadow Streets",
        navHome: "Home",
        navGallery: "Gallery",
        navFaq: "FAQ",
        navTerms: "Terms & Conditions",
        homeTitle: "Shadow Streets",
        googlePlay: "Get it on Google Play",
        appStore: "Get it on App Store",
        galleryTitle: "Game Screenshots",
        faqTitle: "Frequently Asked Questions",
        faqQuestion1: "What is this application about?",
        faqAnswer1: "This application is a mobile game that lets you explore and enjoy strategic gameplay with friends.",
        faqQuestion2: "How can I download the game?",
        faqAnswer2: "You can download the game from the Google Play Store or Apple App Store using the links provided on the home page.",
        faqQuestion3: "Is the game free to play?",
        faqAnswer3: "Yes, the game is free to play with optional in-game purchases available."
    },
    // You can add more languages here
};

function setLanguage(lang = "en") {
    document.querySelectorAll("[data-lang]").forEach(el => {
        const key = el.getAttribute("data-lang");
        if (translations[lang] && translations[lang][key]) {
            el.innerText = translations[lang][key];
        }
    });
}