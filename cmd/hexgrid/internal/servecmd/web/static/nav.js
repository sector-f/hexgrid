// On narrow screens the navigation bar scrolls sideways. Scroll it so that
// the link of the current page is in the middle of the bar.
const nav = document.querySelector('.generator-nav');
const current = nav.querySelector('[aria-current="page"]');
if (current) {
  const left = current.getBoundingClientRect().left - nav.getBoundingClientRect().left + nav.scrollLeft;
  nav.scrollLeft = left - (nav.clientWidth - current.offsetWidth) / 2;
}
