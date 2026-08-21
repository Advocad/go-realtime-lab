const navLinks = [...document.querySelectorAll('nav a[href^="#"]')];
const sections = navLinks.map(link => document.querySelector(link.getAttribute("href"))).filter(Boolean);
function selectSection(id) {
  navLinks.forEach(link => {
    const active = link.getAttribute("href") === `#${id}`;
    link.classList.toggle("active", active);
    if (active) link.setAttribute("aria-current", "location"); else link.removeAttribute("aria-current");
  });
}
const observer = new IntersectionObserver(entries => {
  const visible = entries.filter(entry => entry.isIntersecting).sort((a,b) => b.intersectionRatio-a.intersectionRatio)[0];
  if (visible) selectSection(visible.target.id);
}, { rootMargin:"-20% 0px -60%", threshold:[0,.2,.5] });
sections.forEach(section => observer.observe(section));
if (sections.length) selectSection(location.hash.slice(1) || sections[0].id);
