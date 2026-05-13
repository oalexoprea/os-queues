console.log("GitHub Actions Search Extension: Started");

function fuzzyMatch(pattern, str) {
  pattern = pattern.toLowerCase();
  str = str.toLowerCase();
  let patternIdx = 0;
  let strIdx = 0;
  
  while (patternIdx < pattern.length && strIdx < str.length) {
    if (pattern[patternIdx] === str[strIdx]) {
      patternIdx++;
    }
    strIdx++;
  }
  
  return patternIdx === pattern.length;
}

function injectSearchBox() {
  if (!window.location.pathname.includes('/actions')) return;
  if (document.getElementById('gh-actions-search-input')) return;

  const actionsHeaders = Array.from(document.querySelectorAll('h2')).filter(h2 => h2.textContent.trim() === 'Actions');
  let headerDiv = null;
  if (actionsHeaders.length > 0) {
    headerDiv = actionsHeaders[0].closest('div.d-flex.flex-justify-between');
  }

  // Find the sidebar container that holds the workflows
  const sidebar = document.querySelector('.Layout-sidebar') || document.querySelector('#actions-sidebar');
  
  if (!headerDiv && !sidebar) return;

  const searchContainer = document.createElement('div');
  searchContainer.style.padding = '0 0 16px 0';
  searchContainer.style.marginBottom = '8px';
  searchContainer.style.width = '100%';

  const searchInput = document.createElement('input');
  searchInput.id = 'gh-actions-search-input';
  searchInput.type = 'search';
  searchInput.name = 'query';
  searchInput.autocomplete = 'off';
  searchInput.spellcheck = false;
  searchInput.placeholder = 'Filter workflows (fuzzy)...';
  searchInput.className = 'form-control subnav-search-input width-full f5 tmp-pr-5 flex-auto js-navigation-enable actions-tab-filter-input';
  searchInput.setAttribute('aria-label', 'Filter workflows');

  searchContainer.appendChild(searchInput);

  searchInput.addEventListener('input', (e) => {
    const searchTerm = e.target.value.trim();
    
    // Select all links that point to workflows
    const workflowLinks = document.querySelectorAll('a[href*="/actions/workflows/"]');
    console.log(`Found ${workflowLinks.length} workflow links for filtering`);
    
    workflowLinks.forEach(link => {
      // Find the closest list item container, usually li or div with ActionList-item
      const container = link.closest('li') || link.closest('.ActionList-item') || link.parentElement;
      
      if (!container) return;
      
      const text = link.textContent.trim();
      
      if (!searchTerm || fuzzyMatch(searchTerm, text)) {
        // Important: GitHub uses !important on some display classes, 
        // we might need to remove hidden classes or set display explicitly
        container.style.setProperty('display', '', 'important');
        container.classList.remove('d-none');
      } else {
        container.style.setProperty('display', 'none', 'important');
        container.classList.add('d-none');
      }
    });
  });

  if (headerDiv) {
    headerDiv.parentNode.insertBefore(searchContainer, headerDiv.nextSibling);
  } else if (sidebar) {
    // Inject at the top of the sidebar
    sidebar.insertBefore(searchContainer, sidebar.firstChild);
  }
}

function init() {
  injectSearchBox();
  document.addEventListener('turbo:load', injectSearchBox);
  document.addEventListener('pjax:end', injectSearchBox);
  
  const observer = new MutationObserver((mutations) => {
    if (window.location.pathname.includes('/actions') && !document.getElementById('gh-actions-search-input')) {
      clearTimeout(window.ghSearchTimeout);
      window.ghSearchTimeout = setTimeout(injectSearchBox, 500);
    }
  });

  observer.observe(document.body, { childList: true, subtree: true });
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', init);
} else {
  init();
}