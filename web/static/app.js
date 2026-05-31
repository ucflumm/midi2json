// app.js - Helper functions for piano-light-server HTMX UI

/**
 * Copies a path appended with the current window origin to the clipboard.
 * Shows temporary visual feedback on the button.
 * @param {string} buttonId - The ID of the HTML button clicked
 * @param {string} path - The relative API path to copy
 */
function copyToClipboard(buttonId, path) {
    const fullUrl = window.location.origin + path;
    
    navigator.clipboard.writeText(fullUrl).then(() => {
        const btn = document.getElementById(buttonId);
        if (!btn) return;
        
        // Save original styling/content
        const originalHTML = btn.innerHTML;
        
        // Add visual feedback
        btn.innerHTML = `<span style="color: #10b981;">✓ Copied!</span>`;
        btn.classList.add("btn-success-glow");
        
        // Restore after 2 seconds
        setTimeout(() => {
            btn.innerHTML = originalHTML;
            btn.classList.remove("btn-success-glow");
        }, 2000);
    }).catch(err => {
        console.error("Failed to copy: ", err);
        alert("Copy failed. Here is the URL:\n" + fullUrl);
    });
}
