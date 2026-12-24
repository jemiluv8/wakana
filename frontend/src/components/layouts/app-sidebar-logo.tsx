export function AppSidebarLogo() {
  return (
    <div className="sidebar-logo py-5 pl-1">
      <img
        src="/white-logo-sidebar.webp"
        srcSet="/white-logo-sidebar.webp 1x, /white-logo-sidebar@2x.webp 2x"
        alt="Wakana"
        width={150}
        height={34}
        fetchPriority="high"
        className="expanded"
      />
      <img
        src={"/white-icon.svg"}
        alt="Wakana"
        width={43}
        height={31}
        loading="lazy"
        className="collapsed hidden sm:block"
      />
    </div>
  );
}
